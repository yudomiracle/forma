package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// loadJWTSecret читает секретный ключ для подписи токенов из окружения.
func loadJWTSecret() ([]byte, error) {
	secret := os.Getenv("JWT_SECRET")
	if len(secret) < 32 {
		return nil, errors.New("JWT_SECRET must be set and be at least 32 characters")
	}
	return []byte(secret), nil
}

// createToken записывает новый сеанс и выпускает токен на 24 часа.
// Идентификатор сеанса лежит в токене (поле jti): так сеанс можно отозвать на сервере.
func (a *API) createToken(ctx context.Context, adminID, device string) (string, time.Time, error) {
	now := time.Now()
	expires := now.Add(24 * time.Hour)

	if err := a.admins.PurgeSessions(ctx); err != nil {
		log.Printf("purge sessions error: %v", err)
	}
	sessionID, err := a.admins.CreateSession(ctx, adminID, device, expires)
	if err != nil {
		return "", time.Time{}, err
	}

	claims := jwt.RegisteredClaims{
		ID:        sessionID,
		Subject:   adminID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(expires),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(a.jwtSecret)
	return signed, expires, err
}

type loginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// POST /api/admin/auth/login
func (a *API) login(w http.ResponseWriter, r *http.Request) {
	var in loginInput
	if !decodeJSON(w, r, &in) {
		return
	}
	in.Email = strings.TrimSpace(in.Email)

	// Одно и то же сообщение для "нет такой почты" и "неверный пароль",
	// чтобы нельзя было узнать, какие почты зарегистрированы.
	const badCreds = "invalid email or password"

	admin, found, err := a.admins.GetByEmail(r.Context(), in.Email)
	if err != nil {
		log.Printf("get admin error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !found {
		writeError(w, http.StatusUnauthorized, badCreds)
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(in.Password))
	if err != nil {
		writeError(w, http.StatusUnauthorized, badCreds)
		return
	}

	token, expires, err := a.createToken(r.Context(), admin.ID, deviceName(r.UserAgent()))
	if err != nil {
		log.Printf("create token error: %v", err)
		writeError(w, http.StatusInternalServerError, "could not create token")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"token":      token,
		"expires_at": expires.UTC().Format(time.RFC3339),
	})
}

// POST /api/admin/auth/logout
// Отзывает текущий сеанс: токен перестаёт работать сразу.
func (a *API) logout(w http.ResponseWriter, r *http.Request) {
	if err := a.admins.RevokeSession(r.Context(), authFrom(r).SessionID); err != nil {
		log.Printf("logout error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
