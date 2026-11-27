package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Notifier отправляет сообщения о новых заявках в Telegram.
type Notifier struct {
	token         string
	chatIDs       []string
	adminURL      string
	botUsername   string
	webhookSecret string
	client        *http.Client
	mu            sync.Mutex
	lastSuccessAt *time.Time
}

// NewNotifier читает настройки из окружения:
// TELEGRAM_BOT_TOKEN, TELEGRAM_CHAT_ID (можно несколько через запятую), ADMIN_BASE_URL.
func NewNotifier() *Notifier {
	n := &Notifier{
		token:         strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN")),
		adminURL:      strings.TrimRight(strings.TrimSpace(os.Getenv("ADMIN_BASE_URL")), "/"),
		botUsername:   strings.TrimPrefix(strings.TrimSpace(os.Getenv("TELEGRAM_BOT_USERNAME")), "@"),
		webhookSecret: strings.TrimSpace(os.Getenv("TELEGRAM_WEBHOOK_SECRET")),
		client:        &http.Client{Timeout: 8 * time.Second},
	}
	for _, id := range strings.Split(os.Getenv("TELEGRAM_CHAT_ID"), ",") {
		if id = strings.TrimSpace(id); id != "" {
			n.chatIDs = append(n.chatIDs, id)
		}
	}
	return n
}

// Enabled: уведомления настроены (есть токен и хотя бы один чат).
func (n *Notifier) Enabled() bool {
	return n.token != "" && (len(n.chatIDs) > 0 || n.personalTelegramEnabled())
}

var (
	errTelegramNotConfigured = errors.New("telegram is not configured")
	errTelegramRejected      = errors.New("telegram rejected the request")
)

type telegramGetMeResponse struct {
	OK          bool   `json:"ok"`
	Description string `json:"description"`

	Result struct {
		FirstName string `json:"first_name"`
		Username  string `json:"username"`
	} `json:"result"`
}

// CheckStatus проверяет подключение к Telegram через getMe.
func (n *Notifier) CheckStatus(ctx context.Context) (string, error) {
	if !n.Enabled() {
		return "", errTelegramNotConfigured
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		"https://api.telegram.org/bot"+n.token+"/getMe",
		nil,
	)
	if err != nil {
		return "", err
	}

	resp, err := n.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result telegramGetMeResponse

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK || !result.OK {
		return "", fmt.Errorf(
			"%w: %s",
			errTelegramRejected,
			result.Description,
		)
	}

	botName := result.Result.FirstName

	if botName == "" {
		botName = result.Result.Username
	}

	now := time.Now().UTC()

	n.mu.Lock()
	n.lastSuccessAt = &now
	n.mu.Unlock()

	return botName, nil
}

// LastSuccessAt возвращает время последней успешной проверки.
func (n *Notifier) LastSuccessAt() *time.Time {
	n.mu.Lock()
	defer n.mu.Unlock()

	if n.lastSuccessAt == nil {
		return nil
	}

	t := *n.lastSuccessAt
	return &t
}

// GET /api/admin/integrations/telegram/status
func (a *API) adminTelegramStatus(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	botName, err := a.notifier.CheckStatus(ctx)

	lastSuccess := a.notifier.LastSuccessAt()

	if err != nil {
		connected := false

		response := map[string]any{
			"connected":       &connected,
			"bot_name":        nil,
			"last_success_at": lastSuccess,
			"last_error":      safeErr(err),
		}

		if errors.Is(err, errTelegramNotConfigured) ||
			errors.Is(err, errTelegramRejected) {
			writeJSON(w, http.StatusOK, response)
			return
		}

		// Проверить Telegram не удалось.
		response["connected"] = nil

		writeJSON(w, http.StatusServiceUnavailable, response)
		return
	}

	connected := true

	writeJSON(w, http.StatusOK, map[string]any{
		"connected":       &connected,
		"bot_name":        botName,
		"last_success_at": lastSuccess,
		"last_error":      nil,
	})
}

// safeErr возвращает текст ошибки без адреса запроса:
// в адресе Telegram находится токен бота, его нельзя писать в логи.
func safeErr(err error) string {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err.Error()
	}
	return err.Error()
}

// Send отправляет сообщение во все чаты. Успехом считается доставка хотя бы в один.
func (n *Notifier) Send(ctx context.Context, o Order, personal []int64) error {
	messages := make(map[string]string, len(n.chatIDs)+len(personal))
	sharedText := buildOrderMessage(o, n.adminURL)
	for _, chat := range n.chatIDs {
		messages[chat] = sharedText
	}
	personalText := fmt.Sprintf("Новая заявка FORMA №%d", o.Number)
	if n.adminURL != "" {
		personalText += "\n" + html.EscapeString(n.adminURL) + "/admin/orders/" + o.ID
	}
	for _, id := range personal {
		messages[strconv.FormatInt(id, 10)] = personalText
	}
	if len(messages) == 0 {
		return errTelegramNotConfigured
	}
	results := make(chan error, len(messages))
	for chat, text := range messages {
		go func() {
			results <- n.sendMessage(ctx, chat, text)
		}()
	}
	sent := false
	var lastErr error
	for range messages {
		if err := <-results; err != nil {
			log.Printf("telegram: %s", safeErr(err))
			lastErr = err
			continue
		}
		sent = true
	}
	if !sent {
		return lastErr
	}
	return nil
}

func (n *Notifier) sendMessage(ctx context.Context, chatID, text string) error {
	body, err := json.Marshal(map[string]any{
		"chat_id":                  chatID,
		"text":                     text,
		"parse_mode":               "HTML",
		"disable_web_page_preview": true,
	})
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://api.telegram.org/bot"+n.token+"/sendMessage", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := n.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("telegram returned status %d", resp.StatusCode)
	}
	return nil
}

// formatInt добавляет пробелы между разрядами: 25000 -> "25 000".
func formatInt(n int) string {
	s := strconv.Itoa(n)
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	out := make([]byte, 0, len(s)+len(s)/3+1)
	for i := 0; i < len(s); i++ {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ' ')
		}
		out = append(out, s[i])
	}
	if neg {
		return "-" + string(out)
	}
	return string(out)
}

var langLabels = map[string]string{"ru": "RU", "kk": "KZ", "en": "EN", "zh": "中文"}

// buildOrderMessage собирает текст по формату из ТЗ (всегда на русском).
// Пользовательский ввод экранируется, чтобы не сломать HTML-разметку.
func buildOrderMessage(o Order, adminURL string) string {
	esc := html.EscapeString
	var b strings.Builder

	fmt.Fprintf(&b, "🛒 <b>Новая заявка №%d</b>\n", o.Number)

	if o.ProductName != nil {
		fmt.Fprintf(&b, "Товар: %s\n", esc(*o.ProductName))
		if o.ProductPrice != nil {
			fmt.Fprintf(&b, "Цена: %s ₸ × %d = %s ₸\n",
				formatInt(*o.ProductPrice), o.Quantity, formatInt(*o.ProductPrice*o.Quantity))
		}
	} else {
		b.WriteString("Товар: Общая заявка (без товара)\n")
		fmt.Fprintf(&b, "Количество: %d\n", o.Quantity)
	}

	fmt.Fprintf(&b, "Имя: %s\n", esc(o.CustomerName))
	fmt.Fprintf(&b, "Телефон: %s\n", esc(o.CustomerPhone))
	if o.CustomerEmail != nil {
		fmt.Fprintf(&b, "Email: %s\n", esc(*o.CustomerEmail))
	}
	if o.Comment != nil {
		fmt.Fprintf(&b, "Комментарий: %s\n", esc(*o.Comment))
	}
	fmt.Fprintf(&b, "Язык сайта: %s\n", langLabels[o.Lang])

	if adminURL != "" {
		fmt.Fprintf(&b, "Открыть в админке: %s/admin/orders/%s\n", esc(adminURL), o.ID)
	}
	return b.String()
}

// MarkTelegramSent ставит отметку «уведомление отправлено».
func (s *OrderStore) MarkTelegramSent(ctx context.Context, id string) error {
	_, err := s.db.Exec(ctx, `UPDATE orders SET telegram_sent = true WHERE id = $1::uuid`, id)
	return err
}

// notifyOrder отправляет уведомление в фоне. Сбой Telegram не влияет на заявку:
// она уже сохранена, ошибка только пишется в лог.
func (a *API) notifyOrder(o Order, timeout time.Duration) {
	if !a.notifier.Enabled() {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := a.sendOrderTelegram(ctx, o); err != nil {
		log.Printf("telegram: order #%d not sent: %s", o.Number, safeErr(err))
		return
	}
	if err := a.orders.MarkTelegramSent(ctx, o.ID); err != nil {
		log.Printf("telegram: order #%d sent, but flag not saved: %v", o.Number, err)
	}
}

func (a *API) sendOrderTelegram(ctx context.Context, order Order) error {
	var personal []int64
	if a.notifier.personalTelegramEnabled() {
		var err error
		personal, err = a.admins.TelegramRecipients(ctx)
		if err != nil {
			log.Printf("load telegram recipients: %v", err)
			if len(a.notifier.chatIDs) == 0 {
				return err
			}
		}
	}
	return a.notifier.Send(ctx, order, personal)
}

// POST /api/admin/orders/{id}/notify
func (a *API) adminNotifyOrder(w http.ResponseWriter, r *http.Request) {
	o, found, err := a.orders.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		log.Printf("notify: get order error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "order not found")
		return
	}

	if !a.notifier.Enabled() {
		writeError(w, http.StatusBadGateway, "telegram is not configured")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	if err := a.sendOrderTelegram(ctx, o); err != nil {
		log.Printf("telegram: order #%d not sent: %s", o.Number, safeErr(err))
		writeError(w, http.StatusBadGateway, "telegram request failed")
		return
	}
	if err := a.orders.MarkTelegramSent(ctx, o.ID); err != nil {
		log.Printf("telegram: order #%d sent, but flag not saved: %v", o.Number, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"telegram_sent": true})
}
