package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/mail"
	"strings"
	"time"
	_ "time/tzdata" // база часовых поясов внутри программы: в образе alpine её нет
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

var errEmailTaken = errors.New("email already exists")

// Notifications это флаги уведомлений администратора.
type Notifications struct {
	Orders  bool `json:"orders"`
	Catalog bool `json:"catalog"`
	Weekly  bool `json:"weekly"`
}

// Profile это профиль администратора, как его видит админка.
type Profile struct {
	FirstName        string        `json:"first_name"`
	LastName         string        `json:"last_name"`
	Email            string        `json:"email"`
	Phone            string        `json:"phone"`
	AvatarURL        string        `json:"avatar_url"`
	TimeZone         string        `json:"time_zone"`
	Notifications    Notifications `json:"notifications"`
	TwoFactorEnabled bool          `json:"two_factor_enabled"`
}

const profileCols = `first_name, last_name, email, phone, avatar_url, time_zone,
	notify_orders, notify_catalog, notify_weekly, two_factor_enabled`

func scanProfile(row rowScanner) (Profile, error) {
	var p Profile
	err := row.Scan(&p.FirstName, &p.LastName, &p.Email, &p.Phone, &p.AvatarURL, &p.TimeZone,
		&p.Notifications.Orders, &p.Notifications.Catalog, &p.Notifications.Weekly,
		&p.TwoFactorEnabled)
	return p, err
}

func (s *AdminStore) GetProfile(ctx context.Context, id string) (Profile, bool, error) {
	p, err := scanProfile(s.db.QueryRow(ctx,
		`SELECT `+profileCols+` FROM admin_users WHERE id = $1::uuid`, id))
	if isNotFound(err) {
		return Profile{}, false, nil
	}
	if err != nil {
		return Profile{}, false, err
	}
	return p, true, nil
}

// UpdateProfile заменяет профиль. Если почта занята другим админом, возвращает errEmailTaken.
func (s *AdminStore) UpdateProfile(ctx context.Context, id string, p Profile) (Profile, bool, error) {
	out, err := scanProfile(s.db.QueryRow(ctx,
		`UPDATE admin_users
		    SET first_name = $2, last_name = $3, email = $4, phone = $5, avatar_url = $6,
		        time_zone = $7, notify_orders = $8, notify_catalog = $9, notify_weekly = $10
		  WHERE id = $1::uuid
		  RETURNING `+profileCols,
		id, p.FirstName, p.LastName, p.Email, p.Phone, p.AvatarURL, p.TimeZone,
		p.Notifications.Orders, p.Notifications.Catalog, p.Notifications.Weekly))
	if isUniqueViolation(err) {
		return Profile{}, false, errEmailTaken
	}
	if isNotFound(err) {
		return Profile{}, false, nil
	}
	if err != nil {
		return Profile{}, false, err
	}
	return out, true, nil
}

// PasswordHash возвращает хеш пароля админа.
func (s *AdminStore) PasswordHash(ctx context.Context, id string) (string, bool, error) {
	var hash string
	err := s.db.QueryRow(ctx,
		`SELECT password_hash FROM admin_users WHERE id = $1::uuid`, id).Scan(&hash)
	if isNotFound(err) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return hash, true, nil
}

// SetPassword сохраняет новый хеш и отзывает все сеансы админа: одной транзакцией.
func (s *AdminStore) SetPassword(ctx context.Context, id, hash string) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx,
		`UPDATE admin_users SET password_hash = $2 WHERE id = $1::uuid`, id, hash); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`UPDATE admin_sessions SET revoked_at = now()
		  WHERE admin_id = $1::uuid AND revoked_at IS NULL`, id); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// AvatarInUse говорит, ссылается ли какой-нибудь админ на эту картинку.
func (s *AdminStore) AvatarInUse(ctx context.Context, url string) (bool, error) {
	var used bool
	err := s.db.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM admin_users WHERE avatar_url = $1)`, url).Scan(&used)
	return used, err
}

// profileInput это то, что админка присылает при сохранении профиля.
type profileInput struct {
	FirstName     string         `json:"first_name"`
	LastName      string         `json:"last_name"`
	Email         string         `json:"email"`
	Phone         string         `json:"phone"`
	AvatarURL     string         `json:"avatar_url"`
	TimeZone      string         `json:"time_zone"`
	Notifications *Notifications `json:"notifications"`
}

func (in profileInput) validate() (Profile, map[string]string) {
	fields := map[string]string{}

	first := strings.TrimSpace(in.FirstName)
	if utf8.RuneCountInString(first) > 50 {
		fields["first_name"] = "too_long"
	}
	last := strings.TrimSpace(in.LastName)
	if utf8.RuneCountInString(last) > 50 {
		fields["last_name"] = "too_long"
	}

	email := strings.ToLower(strings.TrimSpace(in.Email))
	switch {
	case email == "":
		fields["email"] = "required"
	case len(email) > 254:
		fields["email"] = "too_long"
	default:
		addr, err := mail.ParseAddress(email)
		if err != nil || addr.Address != email {
			fields["email"] = "invalid_format"
		}
	}

	// телефон необязателен; если указан, то в международном формате
	phone := strings.TrimSpace(in.Phone)
	if phone != "" && !validPhone(phone) {
		fields["phone"] = "invalid_format"
	}

	avatar := strings.TrimSpace(in.AvatarURL)
	if utf8.RuneCountInString(avatar) > 500 {
		fields["avatar_url"] = "too_long"
	}

	zone := strings.TrimSpace(in.TimeZone)
	if zone == "" {
		fields["time_zone"] = "required"
	} else if _, err := time.LoadLocation(zone); err != nil {
		fields["time_zone"] = "invalid_format"
	}

	var notes Notifications
	if in.Notifications == nil {
		fields["notifications"] = "required"
	} else {
		notes = *in.Notifications
	}

	return Profile{
		FirstName:     first,
		LastName:      last,
		Email:         email,
		Phone:         phone,
		AvatarURL:     avatar,
		TimeZone:      zone,
		Notifications: notes,
	}, fields
}

// GET /api/admin/profile
func (a *API) adminGetProfile(w http.ResponseWriter, r *http.Request) {
	p, found, err := a.admins.GetProfile(r.Context(), authFrom(r).AdminID)
	if err != nil {
		log.Printf("get profile error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "profile not found")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// PUT /api/admin/profile
// Двухфакторная защита здесь не меняется: поле two_factor_enabled только для чтения.
func (a *API) adminUpdateProfile(w http.ResponseWriter, r *http.Request) {
	var in profileInput
	if !decodeJSON(w, r, &in) {
		return
	}
	data, fields := in.validate()
	if len(fields) > 0 {
		writeValidation(w, fields)
		return
	}

	id := authFrom(r).AdminID

	// читаем старый профиль, чтобы знать, какая аватарка была
	old, found, err := a.admins.GetProfile(r.Context(), id)
	if err != nil {
		log.Printf("update profile error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "profile not found")
		return
	}

	p, found, err := a.admins.UpdateProfile(r.Context(), id, data)
	if errors.Is(err, errEmailTaken) {
		writeValidation(w, map[string]string{"email": "already_exists"})
		return
	}
	if err != nil {
		log.Printf("update profile error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "profile not found")
		return
	}

	// аватарку заменили или убрали: старый файл больше не нужен
	if old.AvatarURL != "" && old.AvatarURL != p.AvatarURL {
		a.removeUpload(r.Context(), old.AvatarURL)
	}
	writeJSON(w, http.StatusOK, p)
}

type passwordInput struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

// PUT /api/admin/profile/password
// Неверный текущий пароль это 400, а не 401: код 401 значит «войди заново».
func (a *API) adminChangePassword(w http.ResponseWriter, r *http.Request) {
	var in passwordInput
	if !decodeJSON(w, r, &in) {
		return
	}

	fields := map[string]string{}
	if in.CurrentPassword == "" {
		fields["current_password"] = "required"
	}
	switch {
	case in.NewPassword == "":
		fields["new_password"] = "required"
	case utf8.RuneCountInString(in.NewPassword) < 8:
		fields["new_password"] = "too_short"
	case len(in.NewPassword) > 72: // bcrypt не принимает пароли длиннее 72 байт
		fields["new_password"] = "too_long"
	}
	if len(fields) > 0 {
		writeValidation(w, fields)
		return
	}

	id := authFrom(r).AdminID

	hash, found, err := a.admins.PasswordHash(r.Context(), id)
	if err != nil {
		log.Printf("change password error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "profile not found")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.CurrentPassword)) != nil {
		writeValidation(w, map[string]string{"current_password": "invalid_password"})
		return
	}

	newHash, err := bcrypt.GenerateFromPassword([]byte(in.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("change password: hash error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if err := a.admins.SetPassword(r.Context(), id, string(newHash)); err != nil {
		log.Printf("change password: save error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// GET /api/admin/profile/sessions
func (a *API) adminListSessions(w http.ResponseWriter, r *http.Request) {
	info := authFrom(r)
	list, err := a.admins.ListSessions(r.Context(), info.AdminID, info.SessionID)
	if err != nil {
		log.Printf("list sessions error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// DELETE /api/admin/profile/sessions/others
func (a *API) adminRevokeOtherSessions(w http.ResponseWriter, r *http.Request) {
	info := authFrom(r)
	if err := a.admins.RevokeOthers(r.Context(), info.AdminID, info.SessionID); err != nil {
		log.Printf("revoke sessions error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
