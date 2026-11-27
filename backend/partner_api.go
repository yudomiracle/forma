package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// ---------- публичные ----------

// publicPartner это партнёр, как его видит посетитель сайта.
type publicPartner struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	LogoURL    string  `json:"logo_url"`
	WebsiteURL *string `json:"website_url"`
}

// GET /api/partners
func (a *API) listPartners(w http.ResponseWriter, r *http.Request) {
	list, err := a.partners.ListActive(r.Context())
	if err != nil {
		log.Printf("list partners error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	out := make([]publicPartner, 0, len(list))
	for _, p := range list {
		out = append(out, publicPartner{
			ID: p.ID, Name: p.Name, LogoURL: p.LogoURL, WebsiteURL: p.WebsiteURL,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

// ---------- админские ----------

type partnerInput struct {
	Name       string  `json:"name"`
	LogoURL    string  `json:"logo_url"`
	WebsiteURL *string `json:"website_url"`
	IsActive   *bool   `json:"is_active"`
	SortOrder  int     `json:"sort_order"`
}

func (in partnerInput) validate() (partnerData, map[string]string) {
	fields := map[string]string{}

	name := strings.TrimSpace(in.Name)
	switch n := utf8.RuneCountInString(name); {
	case n == 0:
		fields["name"] = "required"
	case n > 100:
		fields["name"] = "too_long"
	}

	logo := strings.TrimSpace(in.LogoURL)
	switch {
	case logo == "":
		fields["logo_url"] = "required"
	case utf8.RuneCountInString(logo) > 500:
		fields["logo_url"] = "too_long"
	}

	// ссылка необязательна: null или пустая строка значит "без ссылки"
	var website *string
	if in.WebsiteURL != nil {
		if v := strings.TrimSpace(*in.WebsiteURL); v != "" {
			u, err := url.Parse(v)
			switch {
			case utf8.RuneCountInString(v) > 500:
				fields["website_url"] = "too_long"
			case err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "":
				fields["website_url"] = "invalid_format"
			default:
				website = &v
			}
		}
	}

	if in.SortOrder < -maxSortOrder || in.SortOrder > maxSortOrder {
		fields["sort_order"] = "out_of_range"
	}

	active := true
	if in.IsActive != nil {
		active = *in.IsActive
	}

	return partnerData{
		Name:       name,
		LogoURL:    logo,
		WebsiteURL: website,
		IsActive:   active,
		SortOrder:  in.SortOrder,
	}, fields
}

// GET /api/admin/partners
func (a *API) adminListPartners(w http.ResponseWriter, r *http.Request) {
	list, err := a.partners.AdminList(r.Context())
	if err != nil {
		log.Printf("admin list partners error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// GET /api/admin/partners/{id}
func (a *API) adminGetPartner(w http.ResponseWriter, r *http.Request) {
	p, found, err := a.partners.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		log.Printf("admin get partner error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "partner not found")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// POST /api/admin/partners
func (a *API) adminCreatePartner(w http.ResponseWriter, r *http.Request) {
	var in partnerInput
	if !decodeJSON(w, r, &in) {
		return
	}
	data, fields := in.validate()
	if len(fields) > 0 {
		writeValidation(w, fields)
		return
	}

	p, err := a.partners.Create(r.Context(), data)
	if err != nil {
		log.Printf("create partner error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

// PUT /api/admin/partners/{id}
func (a *API) adminUpdatePartner(w http.ResponseWriter, r *http.Request) {
	var in partnerInput
	if !decodeJSON(w, r, &in) {
		return
	}
	data, fields := in.validate()
	if len(fields) > 0 {
		writeValidation(w, fields)
		return
	}

	id := r.PathValue("id")

	// читаем старого партнёра, чтобы знать, какой логотип он использовал
	old, found, err := a.partners.Get(r.Context(), id)
	if err != nil {
		log.Printf("update partner error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "partner not found")
		return
	}

	p, found, err := a.partners.Update(r.Context(), id, data)
	if err != nil {
		log.Printf("update partner error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "partner not found")
		return
	}

	// логотип заменили: старый файл больше не нужен
	if old.LogoURL != p.LogoURL {
		a.removeUpload(r.Context(), old.LogoURL)
	}
	writeJSON(w, http.StatusOK, p)
}

// DELETE /api/admin/partners/{id}
func (a *API) adminDeletePartner(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	old, found, err := a.partners.Get(r.Context(), id)
	if err != nil {
		log.Printf("delete partner error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "partner not found")
		return
	}

	deleted, err := a.partners.Delete(r.Context(), id)
	if err != nil {
		log.Printf("delete partner error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !deleted {
		writeError(w, http.StatusNotFound, "partner not found")
		return
	}

	a.removeUpload(r.Context(), old.LogoURL)
	w.WriteHeader(http.StatusNoContent)
}

// removeUpload удаляет файл из uploads/, если на него больше не ссылается
// ни партнёр, ни товар, ни аватарка админа.
// Удаляются только файлы с именами, которые создаёт сам сервер (uuid и расширение).
func (a *API) removeUpload(ctx context.Context, fileURL string) {
	if a.uploadsDB != nil {
		return // сохранённый контент лендинга тоже может ссылаться на изображение
	}
	name, ok := strings.CutPrefix(fileURL, "/uploads/")
	if !ok || !uploadNameRe.MatchString(name) {
		return
	}

	usedByPartner, err := a.partners.LogoInUse(ctx, fileURL)
	if err != nil {
		log.Printf("remove upload: check usage error: %v", err)
		return
	}
	usedByProduct, err := a.products.ImageInUse(ctx, fileURL)
	if err != nil {
		log.Printf("remove upload: check usage error: %v", err)
		return
	}
	usedByAdmin, err := a.admins.AvatarInUse(ctx, fileURL)
	if err != nil {
		log.Printf("remove upload: check usage error: %v", err)
		return
	}
	if usedByPartner || usedByProduct || usedByAdmin {
		return
	}

	err = os.Remove(filepath.Join(a.uploadsDir, name))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("remove upload error: %v", err)
	}
}
