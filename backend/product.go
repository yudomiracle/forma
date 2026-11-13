package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Поддерживаемые языки.
var langs = []string{"ru", "kk", "en", "zh"}

func validLang(l string) bool {
	for _, x := range langs {
		if x == l {
			return true
		}
	}
	return false
}

// Localized это переводимый текст: {"ru": "...", "kk": "...", "en": "...", "zh": "..."}.
type Localized map[string]string

// In возвращает текст на нужном языке, а если перевода нет, то русский.
func (l Localized) In(lang string) string {
	if v := l[lang]; v != "" {
		return v
	}
	return l["ru"]
}

// fullLocalized возвращает объект со всеми четырьмя языками (пустая строка, если перевода нет).
func fullLocalized(m Localized) Localized {
	out := Localized{}
	for _, l := range langs {
		out[l] = m[l]
	}
	return out
}

type Product struct {
	ID          string    `json:"id"`
	Name        Localized `json:"name"`
	Description Localized `json:"description"`
	Price       int       `json:"price"`
	ImageURL    string    `json:"image_url"`
	IsActive    bool      `json:"is_active"`
	SortOrder   int       `json:"sort_order"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	CategoryID  *string   `json:"category_id"`
}

// productData это проверенные данные для создания или изменения товара.
type productData struct {
	Name        Localized
	Description Localized
	Price       int
	ImageURL    string
	IsActive    bool
	SortOrder   int
	CategoryID  *string
}

const productCols = `id::text, name, description, price, image_url, is_active, sort_order, created_at, updated_at, category_id::text`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanProduct(row rowScanner) (Product, error) {
	var p Product
	err := row.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.ImageURL,
		&p.IsActive, &p.SortOrder, &p.CreatedAt, &p.UpdatedAt, &p.CategoryID)
	return p, err
}

// isBadUUID: PostgreSQL не смог разобрать id как UUID (код 22P02).
func isBadUUID(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "22P02"
}

// isNotFound: записи нет, либо id вообще не похож на UUID.
func isNotFound(err error) bool {
	return errors.Is(err, pgx.ErrNoRows) || isBadUUID(err)
}

func collectProducts(rows pgx.Rows) ([]Product, error) {
	defer rows.Close()
	list := []Product{}
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

// escapeLike экранирует символы, которые в LIKE имеют особый смысл.
func escapeLike(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}

// ProductStore работает с таблицей products.
type ProductStore struct {
	db *pgxpool.Pool
}

func NewProductStore(db *pgxpool.Pool) *ProductStore {
	return &ProductStore{db: db}
}

// ListActive возвращает активные товары для публичного сайта.
// Если categorySlug не пустой, только товары этой (активной) категории.
func (s *ProductStore) ListActive(ctx context.Context, categorySlug string) ([]Product, error) {
	query := `SELECT ` + productCols + ` FROM products WHERE is_active`
	args := []any{}
	if categorySlug != "" {
		query += ` AND category_id = (SELECT id FROM categories WHERE slug = $1 AND is_active)`
		args = append(args, categorySlug)
	}
	query += ` ORDER BY sort_order, created_at DESC`

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return collectProducts(rows)
}

// GetActive возвращает один активный товар.
func (s *ProductStore) GetActive(ctx context.Context, id string) (Product, bool, error) {
	p, err := scanProduct(s.db.QueryRow(ctx,
		`SELECT `+productCols+` FROM products WHERE id = $1::uuid AND is_active`, id))
	if isNotFound(err) {
		return Product{}, false, nil
	}
	if err != nil {
		return Product{}, false, err
	}
	return p, true, nil
}

// Get возвращает один товар независимо от статуса (для админки).
func (s *ProductStore) Get(ctx context.Context, id string) (Product, bool, error) {
	p, err := scanProduct(s.db.QueryRow(ctx,
		`SELECT `+productCols+` FROM products WHERE id = $1::uuid`, id))
	if isNotFound(err) {
		return Product{}, false, nil
	}
	if err != nil {
		return Product{}, false, err
	}
	return p, true, nil
}

// ImageInUse говорит, ссылается ли какой-нибудь товар на эту картинку.
func (s *ProductStore) ImageInUse(ctx context.Context, imageURL string) (bool, error) {
	var used bool
	err := s.db.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM products WHERE image_url = $1)`, imageURL).Scan(&used)
	return used, err
}

// AdminList возвращает страницу товаров для админки и общее количество.
// status: all, active или hidden.
func (s *ProductStore) AdminList(ctx context.Context, search, status, categoryID string, page int) ([]Product, int, error) {
	where := []string{}
	args := []any{}

	switch status {
	case "active":
		where = append(where, "is_active")
	case "hidden":
		where = append(where, "NOT is_active")
	}
	switch {
	case categoryID == "none":
		where = append(where, "category_id IS NULL")
	case categoryID != "":
		args = append(args, categoryID)
		where = append(where, fmt.Sprintf("category_id = $%d::uuid", len(args)))
	}
	if search != "" {
		args = append(args, "%"+escapeLike(search)+"%")
		where = append(where, fmt.Sprintf("name->>'ru' ILIKE $%d", len(args)))
	}

	cond := ""
	if len(where) > 0 {
		cond = " WHERE " + strings.Join(where, " AND ")
	}

	var total int
	if err := s.db.QueryRow(ctx, "SELECT count(*) FROM products"+cond, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	pageArgs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)
	query := fmt.Sprintf(
		"SELECT %s FROM products%s ORDER BY sort_order, updated_at DESC LIMIT $%d OFFSET $%d",
		productCols, cond, len(args)+1, len(args)+2)

	rows, err := s.db.Query(ctx, query, pageArgs...)
	if err != nil {
		return nil, 0, err
	}
	list, err := collectProducts(rows)
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (s *ProductStore) Create(ctx context.Context, d productData) (Product, error) {
	return scanProduct(s.db.QueryRow(ctx,
		`INSERT INTO products (name, description, price, image_url, is_active, sort_order, category_id)
		 VALUES ($1, $2, $3, $4, $5, $6, $7::uuid)
		 RETURNING `+productCols,
		d.Name, d.Description, d.Price, d.ImageURL, d.IsActive, d.SortOrder, d.CategoryID))
}

func (s *ProductStore) Update(ctx context.Context, id string, d productData) (Product, bool, error) {
	p, err := scanProduct(s.db.QueryRow(ctx,
		`UPDATE products
		    SET name = $2, description = $3, price = $4, image_url = $5,
		        is_active = $6, sort_order = $7, category_id = $8::uuid, updated_at = now()
		  WHERE id = $1::uuid
		  RETURNING `+productCols,
		id, d.Name, d.Description, d.Price, d.ImageURL, d.IsActive, d.SortOrder, d.CategoryID))
	if isNotFound(err) {
		return Product{}, false, nil
	}
	if err != nil {
		return Product{}, false, err
	}
	return p, true, nil
}

func (s *ProductStore) Delete(ctx context.Context, id string) (bool, error) {
	tag, err := s.db.Exec(ctx, `DELETE FROM products WHERE id = $1::uuid`, id)
	if isBadUUID(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}
