package main

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Admin struct {
	ID                string    `json:"id"`
	Email             string    `json:"email"`
	PasswordHash      string    `json:"-"`
	CreatedAt         time.Time `json:"created_at"`
	CanManageAccounts bool      `json:"can_manage_accounts" db:"can_manage_accounts"`
}

// AdminStore работает с таблицей admin_users в PostgreSQL.
type AdminStore struct {
	db *pgxpool.Pool
}

func NewAdminStore(db *pgxpool.Pool) *AdminStore {
	return &AdminStore{db: db}
}

func (s *AdminStore) CanManageAccounts(ctx context.Context, id string) (bool, error) {
	var allowed bool
	err := s.db.QueryRow(ctx, `SELECT can_manage_accounts FROM admin_users WHERE id = $1::uuid`, id).Scan(&allowed)
	return allowed, err
}

func (s *AdminStore) List(ctx context.Context) ([]Admin, error) {
	rows, err := s.db.Query(ctx, `SELECT id::text, email, created_at, can_manage_accounts FROM admin_users ORDER BY created_at, id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByNameLax[Admin])
}

func (s *AdminStore) DeleteSecondary(ctx context.Context, id string) (bool, error) {
	tag, err := s.db.Exec(ctx, `DELETE FROM admin_users WHERE id = $1::uuid AND NOT can_manage_accounts`, id)
	return tag.RowsAffected() > 0, err
}

func (s *AdminStore) Create(ctx context.Context, email, passwordHash string) (Admin, error) {
	var admin Admin
	err := s.db.QueryRow(ctx, `INSERT INTO admin_users (email, password_hash)
		SELECT $1::text, $2::text WHERE NOT EXISTS (SELECT 1 FROM admin_users WHERE lower(email) = $1)
		ON CONFLICT (email) DO NOTHING
		RETURNING id::text, email, created_at`, email, passwordHash).Scan(&admin.ID, &admin.Email, &admin.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Admin{}, errEmailTaken
	}
	return admin, err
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

// EnsureAdmin создает первого админа, только если в таблице еще нет ни одного.
// Если админ уже есть (в том числе с другой почтой, после смены почты в профиле),
// ничего не делает. Возвращает true, если админ был создан.
func (s *AdminStore) EnsureAdmin(ctx context.Context, email, passwordHash string) (bool, error) {
	tag, err := s.db.Exec(ctx,
		`INSERT INTO admin_users (email, password_hash, can_manage_accounts)
		 SELECT $1::text, $2::text, true
		 WHERE NOT EXISTS (SELECT 1 FROM admin_users)
		 ON CONFLICT DO NOTHING`,
		email, passwordHash,
	)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}
