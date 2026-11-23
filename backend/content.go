package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgxpool"
)

// contentSections это разделы, которые могут быть внутри каждого языка.
var contentSections = map[string]bool{
	"hero":       true,
	"categories": true,
	"about":      true,
	"benefits":   true,
	"projects":   true,
	"partners":   true,
	"contacts":   true,
	"seo":        true,
}

// SiteContent это опубликованный контент сайта.
// Content: {"ru": {"hero": {...}, ...}, "kk": {...}, "en": {...}, "zh": {...}}.
type SiteContent struct {
	Content     json.RawMessage `json:"content"`
	PublishedAt *time.Time      `json:"published_at"`
}

// ContentStore работает с таблицей site_content (в ней всегда одна строка).
type ContentStore struct {
	db *pgxpool.Pool
}

func NewContentStore(db *pgxpool.Pool) *ContentStore {
	return &ContentStore{db: db}
}

func (s *ContentStore) Get(ctx context.Context) (SiteContent, error) {
	var raw string
	var c SiteContent
	err := s.db.QueryRow(ctx,
		`SELECT content::text, published_at FROM site_content WHERE id`).Scan(&raw, &c.PublishedAt)
	c.Content = json.RawMessage(raw)
	return c, err
}

// Publish заменяет весь документ и ставит время публикации.
func (s *ContentStore) Publish(ctx context.Context, content json.RawMessage) (SiteContent, error) {
	var raw string
	var c SiteContent
	err := s.db.QueryRow(ctx,
		`UPDATE site_content SET content = $1::text::jsonb, published_at = now()
		  WHERE id
		  RETURNING content::text, published_at`,
		string(content)).Scan(&raw, &c.PublishedAt)
	c.Content = json.RawMessage(raw)
	return c, err
}

// checkSEO проверяет раздел seo: title до 200 и description до 500 символов.
func checkSEO(fields map[string]string, key string, raw json.RawMessage) {
	var seo map[string]any
	if err := json.Unmarshal(raw, &seo); err != nil {
		fields[key] = "invalid_format"
		return
	}
	limits := map[string]int{"title": 200, "description": 500}
	for name, max := range limits {
		v, ok := seo[name]
		if !ok {
			continue
		}
		s, isString := v.(string)
		switch {
		case !isString:
			fields[key+"."+name] = "invalid_format"
		case utf8.RuneCountInString(s) > max:
			fields[key+"."+name] = "too_long"
		}
	}
}

// validateContent проверяет структуру: языки, внутри них известные разделы.
// Содержимое самих разделов хранится как есть: его формат определяет фронтенд.
func validateContent(raw json.RawMessage) map[string]string {
	fields := map[string]string{}
	if len(raw) == 0 || string(raw) == "null" {
		fields["content"] = "required"
		return fields
	}

	var byLang map[string]json.RawMessage
	if err := json.Unmarshal(raw, &byLang); err != nil || byLang == nil {
		fields["content"] = "invalid_format"
		return fields
	}

	for lang, value := range byLang {
		langKey := "content." + lang
		if !validLang(lang) {
			fields[langKey] = "invalid_format"
			continue
		}
		var sections map[string]json.RawMessage
		if err := json.Unmarshal(value, &sections); err != nil || sections == nil {
			fields[langKey] = "invalid_format"
			continue
		}
		for name, section := range sections {
			key := langKey + "." + name
			if !contentSections[name] {
				fields[key] = "invalid_format"
				continue
			}
			if name == "seo" {
				checkSEO(fields, key, section)
			}
		}
	}
	return fields
}

func (a *API) writeContent(w http.ResponseWriter, r *http.Request) {
	c, err := a.content.Get(r.Context())
	if err != nil {
		log.Printf("get content error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, c)
}

// GET /api/content
// Отдаёт все языки сразу: подстановку русского текста при нехватке перевода делает фронтенд.
func (a *API) getContent(w http.ResponseWriter, r *http.Request) {
	a.writeContent(w, r)
}

// GET /api/admin/content
func (a *API) adminGetContent(w http.ResponseWriter, r *http.Request) {
	a.writeContent(w, r)
}

type contentInput struct {
	Content json.RawMessage `json:"content"`
}

// PUT /api/admin/content
func (a *API) adminPutContent(w http.ResponseWriter, r *http.Request) {
	var in contentInput
	if !decodeJSON(w, r, &in) {
		return
	}
	if fields := validateContent(in.Content); len(fields) > 0 {
		writeValidation(w, fields)
		return
	}

	c, err := a.content.Publish(r.Context(), in.Content)
	if err != nil {
		log.Printf("publish content error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, c)
}
