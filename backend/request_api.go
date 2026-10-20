package main

import (
	"net/http"
	"strings"
	"unicode/utf8"
)

// requestInput это то, что имеет право прислать посетитель лендинга.
// Статуса, ID и даты здесь нет: их выставляет сервер.
type requestInput struct {
	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Message string `json:"message"`
}

// valid проверяет данные и возвращает текст ошибки (пустой, если всё хорошо).
func (in requestInput) valid() string {
	if in.Name == "" {
		return "name is required"
	}
	if utf8.RuneCountInString(in.Name) > 100 {
		return "name is too long"
	}

	digits := 0
	for _, c := range in.Phone {
		switch {
		case c >= '0' && c <= '9':
			digits++
		case strings.ContainsRune("+-() ", c):
			// допустимые символы в номере
		default:
			return "phone contains invalid characters"
		}
	}
	if digits < 10 || digits > 15 {
		return "phone must contain 10-15 digits"
	}

	if utf8.RuneCountInString(in.Message) > 1000 {
		return "message is too long"
	}
	return ""
}

// POST /requests (публичный: любой посетитель может отправить заявку)
func (a *API) createRequest(w http.ResponseWriter, r *http.Request) {
	var in requestInput
	if !decodeJSON(w, r, &in) {
		return
	}

	// убираем лишние пробелы по краям
	in.Name = strings.TrimSpace(in.Name)
	in.Phone = strings.TrimSpace(in.Phone)
	in.Message = strings.TrimSpace(in.Message)

	if msg := in.valid(); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}

	created := a.requests.Create(Request{
		Name:    in.Name,
		Phone:   in.Phone,
		Message: in.Message,
	})

	// посетителю возвращаем только номер заявки, без его данных
	writeJSON(w, http.StatusCreated, map[string]int{"number": created.ID})
}

// GET /admin/requests
// ВНИМАНИЕ: пока без защиты, нужен только для проверки.
// Здесь телефоны, поэтому до появления входа админа
// нельзя выкладывать сервер в интернет.
func (a *API) listRequests(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.requests.List())
}
