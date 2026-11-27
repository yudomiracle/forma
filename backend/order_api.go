package main

import (
	"errors"
	"log"
	"math/rand/v2"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// ---------- публичные ----------

// orderInput это то, что присылает форма на сайте.
type orderInput struct {
	ProductID *string `json:"product_id"`
	Name      string  `json:"name"`
	Phone     string  `json:"phone"`
	Email     string  `json:"email"`
	Quantity  *int    `json:"quantity"`
	Comment   string  `json:"comment"`
	Lang      string  `json:"lang"`
	Consent   bool    `json:"consent"`
	Website   string  `json:"website"` // поле-ловушка для ботов
}

// validPhone: "+" и 10-15 цифр, допустимы пробелы, дефисы и скобки.
func validPhone(s string) bool {
	if !strings.HasPrefix(s, "+") {
		return false
	}
	digits := 0
	for _, c := range s[1:] {
		switch {
		case c >= '0' && c <= '9':
			digits++
		case strings.ContainsRune(" -()", c):
		default:
			return false
		}
	}
	return digits >= 10 && digits <= 15
}

func (in orderInput) validate() (orderData, map[string]string) {
	fields := map[string]string{}

	name := strings.TrimSpace(in.Name)
	switch n := utf8.RuneCountInString(name); {
	case n == 0:
		fields["name"] = "required"
	case n < 2:
		fields["name"] = "too_short"
	case n > 50:
		fields["name"] = "too_long"
	}

	phone := strings.TrimSpace(in.Phone)
	switch {
	case phone == "":
		fields["phone"] = "required"
	case !validPhone(phone):
		fields["phone"] = "invalid_format"
	}

	var email *string
	if e := strings.TrimSpace(in.Email); e != "" {
		addr, err := mail.ParseAddress(e)
		if err != nil || addr.Address != e || len(e) > 254 {
			fields["email"] = "invalid_format"
		} else {
			email = &e
		}
	}

	quantity := 0
	switch {
	case in.Quantity == nil:
		fields["quantity"] = "required"
	case *in.Quantity < 1 || *in.Quantity > 999:
		fields["quantity"] = "out_of_range"
	default:
		quantity = *in.Quantity
	}

	var comment *string
	if c := strings.TrimSpace(in.Comment); c != "" {
		if utf8.RuneCountInString(c) > 500 {
			fields["comment"] = "too_long"
		} else {
			comment = &c
		}
	}

	switch {
	case in.Lang == "":
		fields["lang"] = "required"
	case !validLang(in.Lang):
		fields["lang"] = "invalid_format"
	}

	if !in.Consent {
		fields["consent"] = "consent_required"
	}

	productID := ""
	if in.ProductID != nil {
		productID = strings.TrimSpace(*in.ProductID)
	}

	return orderData{
		ProductID: productID,
		Quantity:  quantity,
		Name:      name,
		Phone:     phone,
		Email:     email,
		Comment:   comment,
		Lang:      in.Lang,
	}, fields
}

// POST /api/orders
func (a *API) createOrder(w http.ResponseWriter, r *http.Request) {
	var in orderInput
	if !decodeJSON(w, r, &in) {
		return
	}

	// Ловушка: человек это поле не видит и не заполняет.
	// Боту отвечаем "успех", но заявку не сохраняем.
	if strings.TrimSpace(in.Website) != "" {
		writeJSON(w, http.StatusCreated, map[string]int{"number": rand.IntN(9000) + 1000})
		return
	}

	data, fields := in.validate()
	if len(fields) > 0 {
		writeValidation(w, fields)
		return
	}

	order, err := a.orders.Create(r.Context(), data)
	if errors.Is(err, errProductNotFound) {
		writeValidation(w, map[string]string{"product_id": "not_found"})
		return
	}
	if err != nil {
		log.Printf("create order error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	if a.notifier.personalTelegramEnabled() {
		// На Vercel контейнер может остановиться сразу после ответа.
		a.notifyOrder(order, 6*time.Second)
	} else {
		go a.notifyOrder(order, 15*time.Second)
	}

	writeJSON(w, http.StatusCreated, map[string]int{"number": order.Number})
}

// ---------- админские ----------

// GET /api/admin/orders?page=1&status=new&date_from=2026-10-01&date_to=2026-10-16
func (a *API) adminListOrders(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	fields := map[string]string{}

	page, err := strconv.Atoi(q.Get("page"))
	if err != nil || page < 1 {
		page = 1
	}

	f := orderFilter{Page: page}

	if s := q.Get("status"); s != "" {
		if !orderStatuses[s] {
			fields["status"] = "invalid_format"
		}
		f.Status = s
	}

	if v := q.Get("date_from"); v != "" {
		t, err := time.Parse("2006-01-02", v)
		if err != nil {
			fields["date_from"] = "invalid_format"
		} else {
			f.From = &t
		}
	}
	if v := q.Get("date_to"); v != "" {
		t, err := time.Parse("2006-01-02", v)
		if err != nil {
			fields["date_to"] = "invalid_format"
		} else {
			end := t.AddDate(0, 0, 1) // включая весь указанный день
			f.To = &end
		}
	}

	if len(fields) > 0 {
		writeValidation(w, fields)
		return
	}

	items, total, newCount, err := a.orders.AdminList(r.Context(), f)
	if err != nil {
		log.Printf("admin list orders error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"items":     items,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
		"new_count": newCount,
	})
}

// GET /api/admin/orders/{id}
func (a *API) adminGetOrder(w http.ResponseWriter, r *http.Request) {
	o, found, err := a.orders.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		log.Printf("get order error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "order not found")
		return
	}
	writeJSON(w, http.StatusOK, o)
}

type orderStatusInput struct {
	Status string `json:"status"`
}

// PATCH /api/admin/orders/{id}
func (a *API) adminUpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	var in orderStatusInput
	if !decodeJSON(w, r, &in) {
		return
	}

	if !orderStatuses[in.Status] {
		writeValidation(w, map[string]string{"status": "invalid_format"})
		return
	}
	if _, ok := allowedFrom[in.Status]; !ok {
		// в статус new вернуться нельзя
		writeValidation(w, map[string]string{"status": "invalid_transition"})
		return
	}

	o, err := a.orders.UpdateStatus(r.Context(), r.PathValue("id"), in.Status)
	switch {
	case errors.Is(err, errOrderNotFound):
		writeError(w, http.StatusNotFound, "order not found")
		return
	case errors.Is(err, errBadTransition):
		writeValidation(w, map[string]string{"status": "invalid_transition"})
		return
	case err != nil:
		log.Printf("update order status error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, o)
}
