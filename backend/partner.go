package main

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Partner struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	LogoURL    string    `json:"logo_url"`
	WebsiteURL *string   `json:"website_url"`
	IsActive   bool      `json:"is_active"`
	SortOrder  int       `json:"sort_order"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// partnerData это проверенные данные для создания или изменения партнёра.
type partnerData struct {
	Name       string
	LogoURL    string
	WebsiteURL *string
	IsActive   bool
	SortOrder  int
}

const partnerCols = `id::text, name, logo_url, website_url, is_active, sort_order, created_at, updated_at`

func scanPartner(row rowScanner) (Partner, error) {
	var p Partner
	err := row.Scan(&p.ID, &p.Name, &p.LogoURL, &p.WebsiteURL,
		&p.IsActive, &p.SortOrder, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}

func collectPartners(rows pgx.Rows) ([]Partner, error) {
	defer rows.Close()
	list := []Partner{}
	for rows.Next() {
		p, err := scanPartner(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

// PartnerStore работает с таблицей partners.
type PartnerStore struct {
	db *pgxpool.Pool
}

func NewPartnerStore(db *pgxpool.Pool) *PartnerStore {
	return &PartnerStore{db: db}
}

// ListActive возвращает активных партнёров для публичного сайта.
func (s *PartnerStore) ListActive(ctx context.Context) ([]Partner, error) {
	rows, err := s.db.Query(ctx,
		`SELECT `+partnerCols+` FROM partners WHERE is_active ORDER BY sort_order, created_at`)
	if err != nil {
		return nil, err
	}
	return collectPartners(rows)
}

// AdminList возвращает всех партнёров для админки.
func (s *PartnerStore) AdminList(ctx context.Context) ([]Partner, error) {
	rows, err := s.db.Query(ctx,
		`SELECT `+partnerCols+` FROM partners ORDER BY sort_order, created_at`)
	if err != nil {
		return nil, err
	}
	return collectPartners(rows)
}

func (s *PartnerStore) Get(ctx context.Context, id string) (Partner, bool, error) {
	p, err := scanPartner(s.db.QueryRow(ctx,
		`SELECT `+partnerCols+` FROM partners WHERE id = $1::uuid`, id))
	if isNotFound(err) {
		return Partner{}, false, nil
	}
	if err != nil {
		return Partner{}, false, err
	}
	return p, true, nil
}

func (s *PartnerStore) Create(ctx context.Context, d partnerData) (Partner, error) {
	return scanPartner(s.db.QueryRow(ctx,
		`INSERT INTO partners (name, logo_url, website_url, is_active, sort_order)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING `+partnerCols,
		d.Name, d.LogoURL, d.WebsiteURL, d.IsActive, d.SortOrder))
}

func (s *PartnerStore) Update(ctx context.Context, id string, d partnerData) (Partner, bool, error) {
	p, err := scanPartner(s.db.QueryRow(ctx,
		`UPDATE partners
		    SET name = $2, logo_url = $3, website_url = $4, is_active = $5,
		        sort_order = $6, updated_at = now()
		  WHERE id = $1::uuid
		  RETURNING `+partnerCols,
		id, d.Name, d.LogoURL, d.WebsiteURL, d.IsActive, d.SortOrder))
	if isNotFound(err) {
		return Partner{}, false, nil
	}
	if err != nil {
		return Partner{}, false, err
	}
	return p, true, nil
}

func (s *PartnerStore) Delete(ctx context.Context, id string) (bool, error) {
	tag, err := s.db.Exec(ctx, `DELETE FROM partners WHERE id = $1::uuid`, id)
	if isBadUUID(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// LogoInUse говорит, ссылается ли какой-нибудь партнёр на этот логотип.
func (s *PartnerStore) LogoInUse(ctx context.Context, logoURL string) (bool, error) {
	var used bool
	err := s.db.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM partners WHERE logo_url = $1)`, logoURL).Scan(&used)
	return used, err
}
