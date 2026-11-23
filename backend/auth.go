package main

import (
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

// createToken выпускает подписанный токен для админа, действует 24 часа.
func (a *API) createToken(adminID string) (string, time.Time, error) {
	now := time.Now()
	expires := now.Add(24 * time.Hour)
	claims := jwt.RegisteredClaims{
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

	token, expires, err := a.createToken(admin.ID)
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
// Токен хранится у клиента, поэтому сервер просто подтверждает выход.
func (a *API) logout(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}
