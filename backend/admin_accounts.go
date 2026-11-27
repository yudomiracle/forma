package main

import (
	"errors"
	"log"
	"net/http"
	"net/mail"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

func (a *API) listAdminAccounts(w http.ResponseWriter, r *http.Request) {
	if !a.checkAccountManager(w, r) {
		return
	}
	admins, err := a.admins.List(r.Context())
	if err != nil {
		log.Printf("list admin accounts: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, admins)
}

func (a *API) createAdminAccount(w http.ResponseWriter, r *http.Request) {
	if !a.checkAccountManager(w, r) {
		return
	}
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	fields := map[string]string{}
	email := strings.ToLower(strings.TrimSpace(input.Email))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > 254 {
		fields["email"] = "invalid_format"
	}
	if utf8.RuneCountInString(input.Password) < 8 || len(input.Password) > 72 {
		fields["password"] = "invalid_length"
	}
	if len(fields) != 0 {
		writeValidation(w, fields)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("hash admin password: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	admin, err := a.admins.Create(r.Context(), email, string(hash))
	if errors.Is(err, errEmailTaken) {
		writeValidation(w, map[string]string{"email": "already_exists"})
		return
	}
	if err != nil {
		log.Printf("create admin account: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusCreated, admin)
}

func (a *API) checkAccountManager(w http.ResponseWriter, r *http.Request) bool {
	allowed, err := a.admins.CanManageAccounts(r.Context(), authFrom(r).AdminID)
	if err != nil {
		log.Printf("check account management permission: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return false
	}
	if !allowed {
		writeError(w, http.StatusForbidden, "only the first administrator can manage accounts")
	}
	return allowed
}

func (a *API) deleteAdminAccount(w http.ResponseWriter, r *http.Request) {
	if !a.checkAccountManager(w, r) {
		return
	}
	id := r.PathValue("id")
	if !uuidRe.MatchString(id) {
		writeError(w, http.StatusNotFound, "admin account not found")
		return
	}
	if strings.EqualFold(id, authFrom(r).AdminID) {
		writeError(w, http.StatusForbidden, "cannot delete the first administrator")
		return
	}
	deleted, err := a.admins.DeleteSecondary(r.Context(), id)
	if err != nil {
		log.Printf("delete admin account: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !deleted {
		writeError(w, http.StatusNotFound, "admin account not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
