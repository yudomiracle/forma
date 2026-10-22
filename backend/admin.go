package main

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Admin struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

// AdminStore работает с таблицей admin_users в PostgreSQL.
type AdminStore struct {
	db *pgxpool.Pool
}

func NewAdminStore(db *pgxpool.Pool) *AdminStore {
	return &AdminStore{db: db}
}

// GetByEmail ищет админа по почте (регистр букв не важен).
// Возвращает: админ, найден ли он, ошибка базы.
func (s *AdminStore) GetByEmail(ctx context.Context, email string) (Admin, bool, error) {
	var a Admin
	err := s.db.QueryRow(ctx,
		`SELECT id::text, email, password_hash, created_at
		   FROM admin_users
		  WHERE lower(email) = lower($1)`,
		email,
	).Scan(&a.ID, &a.Email, &a.PasswordHash, &a.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return Admin{}, false, nil
	}
	if err != nil {
		return Admin{}, false, err
	}
	return a, true, nil
}

// Exists проверяет, есть ли админ с таким id.
func (s *AdminStore) Exists(ctx context.Context, id string) (bool, error) {
	var exists bool
	err := s.db.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM admin_users WHERE id = $1::uuid)`,
		id,
	).Scan(&exists)

	if err != nil {
		// id не похож на UUID (например, токен со старым числовым номером)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
			return false, nil
		}
		return false, err
	}
	return exists, nil
}

// EnsureAdmin создает админа, только если такой почты еще нет.
// Возвращает true, если админ был создан.
func (s *AdminStore) EnsureAdmin(ctx context.Context, email, passwordHash string) (bool, error) {
	tag, err := s.db.Exec(ctx,
		`INSERT INTO admin_users (email, password_hash)
		 VALUES ($1, $2)
		 ON CONFLICT (email) DO NOTHING`,
		email, passwordHash,
	)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}
