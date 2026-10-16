package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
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
func (a *API) createToken(adminID int) (string, error) {
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject:   strconv.Itoa(adminID),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(24 * time.Hour)),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(a.jwtSecret)
}

type loginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// POST /admin/login
func (a *API) login(w http.ResponseWriter, r *http.Request) {
	var in loginInput
	if !decodeJSON(w, r, &in) {
		return
	}
	in.Email = strings.TrimSpace(in.Email)

	// Одно и то же сообщение для "нет такой почты" и "неверный пароль",
	// чтобы нельзя было узнать, какие почты зарегистрированы.
	const badCreds = "invalid email or password"

	admin, found := a.admins.GetByEmail(in.Email)
	if !found {
		writeError(w, http.StatusUnauthorized, badCreds)
		return
	}

	err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(in.Password))
	if err != nil {
		writeError(w, http.StatusUnauthorized, badCreds)
		return
	}

	token, err := a.createToken(admin.ID)
	if err != nil {
		log.Printf("create token error: %v", err)
		writeError(w, http.StatusInternalServerError, "could not create token")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"token": token})
}
