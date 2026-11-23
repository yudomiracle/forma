package main

import (
	"context"
	"errors"
	"log"
	"os"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// seedAdmin создает первого админа при запуске сервера, если в базе еще нет ни одного.
// Почта и пароль берутся из переменных окружения, а не из кода,
// поэтому пароль нигде не хранится в открытом виде.
func (a *API) seedAdmin() error {
	email := strings.ToLower(strings.TrimSpace(os.Getenv("ADMIN_EMAIL")))
	password := os.Getenv("ADMIN_PASSWORD")

	if email == "" || password == "" {
		return errors.New("ADMIN_EMAIL and ADMIN_PASSWORD must be set")
	}
	if len(password) < 8 {
		return errors.New("ADMIN_PASSWORD must be at least 8 characters")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	created, err := a.admins.EnsureAdmin(ctx, email, string(hash))
	if err != nil {
		return err
	}
	if created {
		log.Printf("admin created: %s", email)
	} else {
		log.Printf("admin already exists, seed skipped")
	}
	return nil
}
