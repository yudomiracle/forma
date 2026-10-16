package main

import (
	"errors"
	"log"
	"os"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

// finding admin by email
func (s *AdminStore) GetByEmail(email string) (Admin, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, a := range s.admins {
		if strings.EqualFold(a.Email, email) {
			return a, true
		}
	}
	return Admin{}, false
}

// creating first admin
func (a *API) seedAdmin() error {
	email := strings.TrimSpace(os.Getenv("ADMIN_EMAIL"))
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

	a.admins.Create(Admin{
		Name:         "Admin",
		Email:        email,
		PasswordHash: string(hash),
	})
	log.Printf("admin created: %s", email)
	return nil
}
