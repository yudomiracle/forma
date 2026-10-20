package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"
)

// writeJSON отправляет клиенту ответ в формате JSON с нужным статус-кодом.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode error: %v", err)
	}
}

// apiError это ошибка в формате контракта:
// {"error": {"code": "...", "message": "...", "fields": {...}}}
type apiError struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

// errorCode подбирает код ошибки по HTTP-статусу.
func errorCode(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "VALIDATION_ERROR"
	case http.StatusUnauthorized:
		return "UNAUTHORIZED"
	case http.StatusNotFound:
		return "NOT_FOUND"
	case http.StatusRequestEntityTooLarge:
		return "FILE_TOO_LARGE"
	case http.StatusUnsupportedMediaType:
		return "UNSUPPORTED_FILE_TYPE"
	case http.StatusTooManyRequests:
		return "TOO_MANY_REQUESTS"
	case http.StatusBadGateway:
		return "TELEGRAM_ERROR"
	default:
		return "INTERNAL_ERROR"
	}
}

// writeError отправляет ошибку без списка полей.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]apiError{
		"error": {Code: errorCode(status), Message: msg},
	})
}

// writeValidation отправляет 400 со списком полей, не прошедших проверку.
// Ключ это имя поля, значение это код причины (required, too_long, ...).
func writeValidation(w http.ResponseWriter, fields map[string]string) {
	writeJSON(w, http.StatusBadRequest, map[string]apiError{
		"error": {Code: "VALIDATION_ERROR", Message: "Validation failed", Fields: fields},
	})
}

// decodeJSON читает тело запроса в структуру dst.
// Возвращает false, если JSON некорректный (ответ клиенту уже отправлен).
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // максимум 1 МБ
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return false
	}
	return true
}

// parseID достает {id} из адреса и превращает его в число.
// Возвращает false, если id некорректный (ответ клиенту уже отправлен).
func parseID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "not found")
		return 0, false
	}
	return id, true
}

// logging пишет в консоль метод, путь и время обработки каждого запроса.
func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %v", r.Method, r.URL.Path, time.Since(start))
	})
}
