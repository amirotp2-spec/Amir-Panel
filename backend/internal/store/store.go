// Package store is the data access layer over the SQL database.
package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"amirpanel/internal/auth"
	"amirpanel/internal/database"
	"amirpanel/internal/models"
)

// Store groups all persistence operations.
type Store struct {
	DB *database.DB
}

// New creates a Store.
func New(db *database.DB) *Store { return &Store{DB: db} }

// --- admins --------------------------------------------------------------

// HasAdmin reports whether any administrator account exists.
func (s *Store) HasAdmin(ctx context.Context) (bool, error) {
	var one int
	err := s.DB.Get(ctx, `SELECT 1 FROM admins LIMIT 1`, []any{&one})
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// CreateAdmin inserts the first administrator (initial setup).
func (s *Store) CreateAdmin(ctx context.Context, username, passwordHash string) (int64, error) {
	return s.DB.Insert(ctx,
		`INSERT INTO admins (username, password_hash) VALUES (?, ?)`, username, passwordHash)
}

// AdminWithHash returns the admin row plus its password hash.
func (s *Store) AdminWithHash(ctx context.Context, username string) (*models.Admin, string, error) {
	var a models.Admin
	var hash string
	var lastLogin sql.NullTime
	err := s.DB.Get(ctx,
		`SELECT id, username, password_hash, created_at, updated_at, last_login_at FROM admins WHERE username = ?`,
		[]any{&a.ID, &a.Username, &hash, &a.CreatedAt, &a.UpdatedAt, &lastLogin}, username)
	if err != nil {
		return nil, "", err
	}
	if lastLogin.Valid {
		a.LastLoginAt = &lastLogin.Time
	}
	return &a, hash, nil
}

// UpdateAdminLastLogin stamps the last successful login time.
func (s *Store) UpdateAdminLastLogin(ctx context.Context, adminID int64) error {
	_, err := s.DB.Exec(ctx, `UPDATE admins SET last_login_at = ? WHERE id = ?`, time.Now().UTC(), adminID)
	return err
}

// UpdateAdminPassword replaces the stored password hash.
func (s *Store) UpdateAdminPassword(ctx context.Context, adminID int64, username, newHash string) error {
	_, err := s.DB.Exec(ctx,
		`UPDATE admins SET password_hash = ?, updated_at = ? WHERE id = ?`, newHash, time.Now().UTC(), adminID)
	return err
}

// AdminByUsername fetches an admin without hash.
func (s *Store) AdminByUsername(ctx context.Context, username string) (*models.Admin, error) {
	a, _, err := s.AdminWithHash(ctx, username)
	return a, err
}

// --- settings ------------------------------------------------------------

// DefaultSettings are seeded on first run and shown/edited in Settings UI.
var DefaultSettings = map[string]string{
	"language":                 "fa",
	"theme":                    "dark",
	"session_ttl_hours":        "24",
	"quota_policy":             "disable_client", // enforced: disable client when quota reached
	"expire_policy":            "disable_client", // enforced: disable client when expired
	"traffic_interval_seconds": "30",
	"subscription_base_url":    "",
	"backup_retention":         "20",
	"xray_loglevel":            "warning",
	"public_site_url":          "",
}

// AllSettings returns every setting merged over the defaults.
func (s *Store) AllSettings(ctx context.Context) (map[string]string, error) {
	out := make(map[string]string, len(DefaultSettings))
	for k, v := range DefaultSettings {
		out[k] = v
	}
	rows, err := s.DB.Query(ctx, `SELECT key, value FROM settings`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}

// SaveSettings upserts a set of settings (audit handled by caller).
func (s *Store) SaveSettings(ctx context.Context, values map[string]string) error {
	return s.DB.WithTx(ctx, func(tx *database.Tx) error {
		for k, v := range values {
			if _, err := tx.Exec(ctx,
				`INSERT INTO settings (key, value) VALUES (?, ?)
				 ON CONFLICT(key) DO UPDATE SET value = excluded.value`, k, v); err != nil {
				return err
			}
		}
		return nil
	})
}

// --- audit ---------------------------------------------------------------

// Logs lists audit entries with optional action filter and limit.
func (s *Store) Logs(ctx context.Context, action string, limit int) ([]models.AuditLog, error) {
	if limit <= 0 || limit > 1000 {
		limit = 200
	}
	q := `SELECT id, ts, admin_id, username, action, target, detail, ip FROM audit_logs`
	var args []any
	if action != "" {
		q += ` WHERE action = ?`
		args = append(args, action)
	}
	q += ` ORDER BY ts DESC LIMIT ?`
	args = append(args, limit)
	rows, err := s.DB.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.AuditLog
	for rows.Next() {
		var l models.AuditLog
		var admin sql.NullInt64
		if err := rows.Scan(&l.ID, &l.TS, &admin, &l.Username, &l.Action, &l.Target, &l.Detail, &l.IP); err != nil {
			return nil, err
		}
		if admin.Valid {
			l.AdminID = &admin.Int64
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// --- helpers -------------------------------------------------------------

// RandomSubToken returns a fresh subscription token.
func RandomSubToken() string { return auth.RandomToken(24) }
