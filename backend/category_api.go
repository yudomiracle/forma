package main

import (
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	slugRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

// ---------- публичные ----------

// publicCategory это категория на одном языке, как ее видит посетитель сайта.
type publicCategory struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

func toPublicCategory(c Category, lang string) publicCategory {
	return publicCategory{ID: c.ID, Slug: c.Slug, Name: c.Name.In(lang)}
}

// GET /api/categories?lang=kk
func (a *API) listCategories(w http.ResponseWriter, r *http.Request) {
	lang := requestLang(r)

	list, err := a.categories.ListActive(r.Context())
	if err != nil {
		log.Printf("list categories error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	out := make([]publicCategory, 0, len(list))
	for _, c := range list {
		out = append(out, toPublicCategory(c, lang))
	}
	writeJSON(w, http.StatusOK, out)
}

// checkCategory проверяет, что category_id указывает на существующую категорию.
// Если нет, сама отвечает клиенту и возвращает false.
func (a *API) checkCategory(w http.ResponseWriter, r *http.Request, id *string) bool {
	if id == nil {
		return true
	}
	ok, err := a.categories.Exists(r.Context(), *id)
	if err != nil {
		log.Printf("check category error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return false
	}
	if !ok {
		writeValidation(w, map[string]string{"category_id": "not_found"})
		return false
	}
	return true
}

// ---------- админские ----------

// toAdminCategory возвращает категорию со всеми четырьмя языками.
func toAdminCategory(c Category) Category {
	c.Name = fullLocalized(c.Name)
	return c
}

type categoryInput struct {
	Slug      string    `json:"slug"`
	Name      Localized `json:"name"`
	IsActive  *bool     `json:"is_active"`
	SortOrder int       `json:"sort_order"`
}

func (in categoryInput) validate() (categoryData, map[string]string) {
	fields := map[string]string{}

	slug := strings.TrimSpace(in.Slug)
	switch n := utf8.RuneCountInString(slug); {
	case n == 0:
		fields["slug"] = "required"
	case n < 2:
		fields["slug"] = "too_short"
	case n > 60:
		fields["slug"] = "too_long"
	case !slugRe.MatchString(slug):
		fields["slug"] = "invalid_format"
	}

	name := checkLocalized(fields, "name", in.Name, 100)

	if in.SortOrder < -maxSortOrder || in.SortOrder > maxSortOrder {
		fields["sort_order"] = "out_of_range"
	}

	active := true
	if in.IsActive != nil {
		active = *in.IsActive
	}

	return categoryData{
		Slug:      slug,
		Name:      name,
		IsActive:  active,
		SortOrder: in.SortOrder,
	}, fields
}

// GET /api/admin/categories
func (a *API) adminListCategories(w http.ResponseWriter, r *http.Request) {
	list, err := a.categories.AdminList(r.Context())
	if err != nil {
		log.Printf("admin list categories error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	out := make([]Category, 0, len(list))
	for _, c := range list {
		out = append(out, toAdminCategory(c))
	}
	writeJSON(w, http.StatusOK, out)
}

// GET /api/admin/categories/{id}
func (a *API) adminGetCategory(w http.ResponseWriter, r *http.Request) {
	c, found, err := a.categories.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		log.Printf("admin get category error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "category not found")
		return
	}
	writeJSON(w, http.StatusOK, toAdminCategory(c))
}

// POST /api/admin/categories
func (a *API) adminCreateCategory(w http.ResponseWriter, r *http.Request) {
	var in categoryInput
	if !decodeJSON(w, r, &in) {
		return
	}
	data, fields := in.validate()
	if len(fields) > 0 {
		writeValidation(w, fields)
		return
	}

	c, err := a.categories.Create(r.Context(), data)
	if errors.Is(err, errSlugTaken) {
		writeValidation(w, map[string]string{"slug": "already_exists"})
		return
	}
	if err != nil {
		log.Printf("create category error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusCreated, toAdminCategory(c))
}

// PUT /api/admin/categories/{id}
func (a *API) adminUpdateCategory(w http.ResponseWriter, r *http.Request) {
	var in categoryInput
	if !decodeJSON(w, r, &in) {
		return
	}
	data, fields := in.validate()
	if len(fields) > 0 {
		writeValidation(w, fields)
		return
	}

	c, found, err := a.categories.Update(r.Context(), r.PathValue("id"), data)
	if errors.Is(err, errSlugTaken) {
		writeValidation(w, map[string]string{"slug": "already_exists"})
		return
	}
	if err != nil {
		log.Printf("update category error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "category not found")
		return
	}
	writeJSON(w, http.StatusOK, toAdminCategory(c))
}

// DELETE /api/admin/categories/{id}
// Товары категории остаются, у них category_id становится null.
func (a *API) adminDeleteCategory(w http.ResponseWriter, r *http.Request) {
	deleted, err := a.categories.Delete(r.Context(), r.PathValue("id"))
	if err != nil {
		log.Printf("delete category error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !deleted {
		writeError(w, http.StatusNotFound, "category not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
