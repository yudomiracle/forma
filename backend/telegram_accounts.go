package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
)

var telegramUsername = regexp.MustCompile(`^[A-Za-z0-9_]{5,32}$`)

func (n *Notifier) personalTelegramEnabled() bool {
	return n.token != "" && n.webhookSecret != "" && telegramUsername.MatchString(n.botUsername)
}

func (a *API) profileTelegram(w http.ResponseWriter, r *http.Request) {
	var linked bool
	err := a.admins.db.QueryRow(r.Context(), `SELECT telegram_chat_id IS NOT NULL FROM admin_users WHERE id = $1`, authFrom(r).AdminID).Scan(&linked)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"linked": linked, "available": a.notifier.personalTelegramEnabled()})
}

func (a *API) startTelegramLink(w http.ResponseWriter, r *http.Request) {
	if !a.notifier.personalTelegramEnabled() {
		writeError(w, http.StatusServiceUnavailable, "telegram is not configured")
		return
	}
	var entropy [24]byte
	if _, err := rand.Read(entropy[:]); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	token := base64.RawURLEncoding.EncodeToString(entropy[:])
	hash := sha256.Sum256([]byte(token))
	_, err := a.admins.db.Exec(r.Context(), `INSERT INTO admin_telegram_links (admin_id, token_hash, expires_at)
		VALUES ($1, $2, now() + interval '10 minutes')
		ON CONFLICT (admin_id) DO UPDATE SET token_hash = excluded.token_hash, expires_at = excluded.expires_at`,
		authFrom(r).AdminID, hash[:])
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]string{"url": "https://t.me/" + a.notifier.botUsername + "?start=forma_" + token})
}

func (a *API) unlinkTelegram(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := authFrom(r).AdminID
	tx, err := a.admins.db.Begin(ctx)
	if err == nil {
		defer tx.Rollback(ctx)
		_, err = tx.Exec(ctx, `DELETE FROM admin_telegram_links WHERE admin_id = $1`, id)
	}
	if err == nil {
		_, err = tx.Exec(ctx, `UPDATE admin_users SET telegram_chat_id = NULL WHERE id = $1`, id)
	}
	if err == nil {
		err = tx.Commit(ctx)
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) telegramWebhook(w http.ResponseWriter, r *http.Request) {
	secret := r.Header.Get("X-Telegram-Bot-Api-Secret-Token")
	if !a.notifier.personalTelegramEnabled() || subtle.ConstantTimeCompare([]byte(secret), []byte(a.notifier.webhookSecret)) != 1 {
		writeError(w, http.StatusForbidden, "invalid webhook secret")
		return
	}
	var update struct {
		Message struct {
			Text string `json:"text"`
			Chat struct {
				ID   int64  `json:"id"`
				Type string `json:"type"`
			} `json:"chat"`
		} `json:"message"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&update); err != nil {
		writeError(w, http.StatusBadRequest, "invalid telegram update")
		return
	}
	message := update.Message
	token, ok := strings.CutPrefix(message.Text, "/start forma_")
	if !ok || message.Chat.Type != "private" || message.Chat.ID <= 0 || len(token) != 32 {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	hash := sha256.Sum256([]byte(token))
	var id string
	err := a.admins.db.QueryRow(r.Context(), `WITH link AS (
		DELETE FROM admin_telegram_links WHERE token_hash = $1 AND expires_at > now() RETURNING admin_id
	)
	UPDATE admin_users AS a SET telegram_chat_id = $2 FROM link WHERE a.id = link.admin_id RETURNING a.id::text`,
		hash[:], message.Chat.ID).Scan(&id)
	text := "Telegram привязан к вашему аккаунту FORMA."
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		text = "Эта ссылка уже использована или истекла. Получите новую в профиле FORMA."
	case isUniqueViolation(err):
		text = "Этот Telegram уже привязан к другому аккаунту FORMA."
	case err != nil:
		log.Printf("link telegram: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"method": "sendMessage", "chat_id": message.Chat.ID, "text": text})
}

func (s *AdminStore) TelegramRecipients(ctx context.Context) ([]int64, error) {
	rows, err := s.db.Query(ctx, `SELECT telegram_chat_id FROM admin_users WHERE telegram_chat_id IS NOT NULL AND notify_orders`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}
