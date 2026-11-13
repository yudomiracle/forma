package main

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errSlugTaken = errors.New("slug already exists")

type Category struct {
	ID        string    `json:"id"`
	Slug      string    `json:"slug"`
	Name      Localized `json:"name"`
	IsActive  bool      `json:"is_active"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// categoryData это проверенные данные для создания или изменения категории.
type categoryData struct {
	Slug      string
	Name      Localized
	IsActive  bool
	SortOrder int
}

const categoryCols = `id::text, slug, name, is_active, sort_order, created_at, updated_at`

func scanCategory(row rowScanner) (Category, error) {
	var c Category
	err := row.Scan(&c.ID, &c.Slug, &c.Name, &c.IsActive, &c.SortOrder, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

// isUniqueViolation: нарушено правило уникальности (код 23505).
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func collectCategories(rows pgx.Rows) ([]Category, error) {
	defer rows.Close()
	list := []Category{}
	for rows.Next() {
		c, err := scanCategory(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

// CategoryStore работает с таблицей categories.
type CategoryStore struct {
	db *pgxpool.Pool
}

func NewCategoryStore(db *pgxpool.Pool) *CategoryStore {
	return &CategoryStore{db: db}
}

// ListActive возвращает активные категории для публичного сайта.
func (s *CategoryStore) ListActive(ctx context.Context) ([]Category, error) {
	rows, err := s.db.Query(ctx,
		`SELECT `+categoryCols+` FROM categories WHERE is_active ORDER BY sort_order, created_at`)
	if err != nil {
		return nil, err
	}
	return collectCategories(rows)
}

// ActiveMap возвращает активные категории в виде словаря id -> категория.
func (s *CategoryStore) ActiveMap(ctx context.Context) (map[string]Category, error) {
	list, err := s.ListActive(ctx)
	if err != nil {
		return nil, err
	}
	m := make(map[string]Category, len(list))
	for _, c := range list {
		m[c.ID] = c
	}
	return m, nil
}

// AdminList возвращает все категории для админки.
func (s *CategoryStore) AdminList(ctx context.Context) ([]Category, error) {
	rows, err := s.db.Query(ctx,
		`SELECT `+categoryCols+` FROM categories ORDER BY sort_order, created_at`)
	if err != nil {
		return nil, err
	}
	return collectCategories(rows)
}

func (s *CategoryStore) Get(ctx context.Context, id string) (Category, bool, error) {
	c, err := scanCategory(s.db.QueryRow(ctx,
		`SELECT `+categoryCols+` FROM categories WHERE id = $1::uuid`, id))
	if isNotFound(err) {
		return Category{}, false, nil
	}
	if err != nil {
		return Category{}, false, err
	}
	return c, true, nil
}

// Exists проверяет, есть ли категория с таким id.
func (s *CategoryStore) Exists(ctx context.Context, id string) (bool, error) {
	var exists bool
	err := s.db.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM categories WHERE id = $1::uuid)`, id).Scan(&exists)
	if isBadUUID(err) {
		return false, nil
	}
	return exists, err
}

// Create добавляет категорию. Если slug уже занят, возвращает errSlugTaken.
func (s *CategoryStore) Create(ctx context.Context, d categoryData) (Category, error) {
	c, err := scanCategory(s.db.QueryRow(ctx,
		`INSERT INTO categories (slug, name, is_active, sort_order)
		 VALUES ($1, $2, $3, $4)
		 RETURNING `+categoryCols,
		d.Slug, d.Name, d.IsActive, d.SortOrder))
	if isUniqueViolation(err) {
		return Category{}, errSlugTaken
	}
	return c, err
}

func (s *CategoryStore) Update(ctx context.Context, id string, d categoryData) (Category, bool, error) {
	c, err := scanCategory(s.db.QueryRow(ctx,
		`UPDATE categories
		    SET slug = $2, name = $3, is_active = $4, sort_order = $5, updated_at = now()
		  WHERE id = $1::uuid
		  RETURNING `+categoryCols,
		id, d.Slug, d.Name, d.IsActive, d.SortOrder))
	if isUniqueViolation(err) {
		return Category{}, false, errSlugTaken
	}
	if isNotFound(err) {
		return Category{}, false, nil
	}
	if err != nil {
		return Category{}, false, err
	}
	return c, true, nil
}

// Delete удаляет категорию. Товары остаются, у них category_id становится пустым.
func (s *CategoryStore) Delete(ctx context.Context, id string) (bool, error) {
	tag, err := s.db.Exec(ctx, `DELETE FROM categories WHERE id = $1::uuid`, id)
	if isBadUUID(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}
