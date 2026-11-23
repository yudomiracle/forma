package main

import (
	"context"
	"log"
	"strings"
	"time"
)

// Session это вход администратора с одного устройства.
type Session struct {
	ID         string    `json:"id"`
	Device     string    `json:"device"`
	LastSeenAt time.Time `json:"last_seen_at"`
	Current    bool      `json:"current"`
}

// deviceName превращает заголовок User-Agent в короткую подпись: "Chrome, macOS".
func deviceName(ua string) string {
	browser := ""
	switch {
	case strings.Contains(ua, "Edg/"):
		browser = "Edge"
	case strings.Contains(ua, "OPR/"):
		browser = "Opera"
	case strings.Contains(ua, "Firefox/"):
		browser = "Firefox"
	case strings.Contains(ua, "Chrome/"), strings.Contains(ua, "CriOS/"):
		browser = "Chrome"
	case strings.Contains(ua, "Safari/"):
		browser = "Safari"
	}

	system := ""
	switch {
	case strings.Contains(ua, "iPhone"), strings.Contains(ua, "iPad"):
		system = "iOS"
	case strings.Contains(ua, "Android"):
		system = "Android"
	case strings.Contains(ua, "Windows"):
		system = "Windows"
	case strings.Contains(ua, "Mac OS X"), strings.Contains(ua, "Macintosh"):
		system = "macOS"
	case strings.Contains(ua, "Linux"):
		system = "Linux"
	}

	switch {
	case browser != "" && system != "":
		return browser + ", " + system
	case browser != "":
		return browser
	case system != "":
		return system
	}
	return "Неизвестное устройство"
}

// CreateSession записывает новый сеанс и возвращает его id.
func (s *AdminStore) CreateSession(ctx context.Context, adminID, device string, expires time.Time) (string, error) {
	var id string
	err := s.db.QueryRow(ctx,
		`INSERT INTO admin_sessions (admin_id, device, expires_at)
		 VALUES ($1::uuid, $2, $3)
		 RETURNING id::text`,
		adminID, device, expires).Scan(&id)
	return id, err
}

// PurgeSessions удаляет давно истёкшие и отозванные сеансы.
func (s *AdminStore) PurgeSessions(ctx context.Context) error {
	_, err := s.db.Exec(ctx,
		`DELETE FROM admin_sessions
		  WHERE expires_at < now() - interval '7 days'
		     OR revoked_at < now() - interval '7 days'`)
	return err
}

// SessionActive говорит, что сеанс существует, принадлежит этому админу,
// не отозван и не истёк. Заодно обновляет время последней активности
// (не чаще раза в минуту).
func (s *AdminStore) SessionActive(ctx context.Context, sessionID, adminID string) (bool, error) {
	var active bool
	err := s.db.QueryRow(ctx,
		`SELECT EXISTS (
		     SELECT 1 FROM admin_sessions
		      WHERE id = $1::uuid AND admin_id = $2::uuid
		        AND revoked_at IS NULL AND expires_at > now())`,
		sessionID, adminID).Scan(&active)
	if isBadUUID(err) {
		return false, nil
	}
	if err != nil || !active {
		return false, err
	}

	_, err = s.db.Exec(ctx,
		`UPDATE admin_sessions SET last_seen_at = now()
		  WHERE id = $1::uuid AND last_seen_at < now() - interval '1 minute'`,
		sessionID)
	if err != nil {
		log.Printf("touch session error: %v", err)
	}
	return true, nil
}

// ListSessions возвращает действующие сеансы админа, самые свежие первыми.
func (s *AdminStore) ListSessions(ctx context.Context, adminID, currentID string) ([]Session, error) {
	rows, err := s.db.Query(ctx,
		`SELECT id::text, device, last_seen_at
		   FROM admin_sessions
		  WHERE admin_id = $1::uuid AND revoked_at IS NULL AND expires_at > now()
		  ORDER BY last_seen_at DESC`,
		adminID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []Session{}
	for rows.Next() {
		var x Session
		if err := rows.Scan(&x.ID, &x.Device, &x.LastSeenAt); err != nil {
			return nil, err
		}
		x.Current = x.ID == currentID
		list = append(list, x)
	}
	return list, rows.Err()
}

// RevokeSession отзывает один сеанс (выход).
func (s *AdminStore) RevokeSession(ctx context.Context, sessionID string) error {
	_, err := s.db.Exec(ctx,
		`UPDATE admin_sessions SET revoked_at = now()
		  WHERE id = $1::uuid AND revoked_at IS NULL`,
		sessionID)
	if isBadUUID(err) {
		return nil
	}
	return err
}

// RevokeOthers отзывает все сеансы админа, кроме текущего.
func (s *AdminStore) RevokeOthers(ctx context.Context, adminID, currentID string) error {
	_, err := s.db.Exec(ctx,
		`UPDATE admin_sessions SET revoked_at = now()
		  WHERE admin_id = $1::uuid AND id <> $2::uuid AND revoked_at IS NULL`,
		adminID, currentID)
	return err
}
