package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"

	"amirpanel/internal/database"
	"amirpanel/internal/models"
)

// SessionManager issues and validates server side sessions.
// Only the SHA-256 of the session token is persisted.
type SessionManager struct {
	db  *database.DB
	ttl time.Duration
	mu  sync.Mutex
}

// NewSessionManager builds a manager with the given absolute TTL.
func NewSessionManager(db *database.DB, ttl time.Duration) *SessionManager {
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	return &SessionManager{db: db, ttl: ttl}
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// Create issues a new session and returns (token, csrfToken).
func (m *SessionManager) Create(ctx context.Context, adminID int64, ip, ua string) (string, string, error) {
	token := RandomToken(32)
	csrf := RandomToken(32)
	now := time.Now().UTC()
	_, err := m.db.Exec(ctx,
		`INSERT INTO sessions (token_hash, admin_id, csrf, created_at, expires_at, last_seen, ip, user_agent)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		hashToken(token), adminID, csrf, now, now.Add(m.ttl), now, ip, ua)
	if err != nil {
		return "", "", err
	}
	return token, csrf, nil
}

// Validate resolves a token to its session, sliding the expiry forward when
// the session was seen more than 5 minutes ago.
func (m *SessionManager) Validate(ctx context.Context, token string) (*models.SessionRow, error) {
	if token == "" {
		return nil, errors.New("empty token")
	}
	var s models.SessionRow
	err := m.db.Get(ctx,
		`SELECT id, token_hash, admin_id, csrf, created_at, expires_at, last_seen, ip, user_agent
		 FROM sessions WHERE token_hash = ?`,
		[]any{&s.ID, &s.TokenHash, &s.AdminID, &s.CSRF, &s.CreatedAt, &s.ExpiresAt, &s.LastSeen, &s.IP, &s.UserAgent},
		hashToken(token))
	if err != nil {
		return nil, errors.New("session not found")
	}
	if time.Now().UTC().After(s.ExpiresAt) {
		_ = m.destroy(ctx, s.TokenHash)
		return nil, errors.New("session expired")
	}
	// Sliding expiration: extend at most once per 5 minutes.
	if time.Since(s.LastSeen) > 5*time.Minute {
		m.mu.Lock()
		_, _ = m.db.Exec(ctx,
			`UPDATE sessions SET last_seen = ?, expires_at = ? WHERE id = ?`,
			time.Now().UTC(), time.Now().UTC().Add(m.ttl), s.ID)
		m.mu.Unlock()
	}
	return &s, nil
}

// Destroy removes a session by its raw token.
func (m *SessionManager) Destroy(ctx context.Context, token string) error {
	return m.destroy(ctx, hashToken(token))
}

func (m *SessionManager) destroy(ctx context.Context, tokenHash string) error {
	_, err := m.db.Exec(ctx, `DELETE FROM sessions WHERE token_hash = ?`, tokenHash)
	return err
}

// Purge deletes expired sessions; called periodically.
func (m *SessionManager) Purge(ctx context.Context) error {
	_, err := m.db.Exec(ctx, `DELETE FROM sessions WHERE expires_at < ?`, time.Now().UTC())
	return err
}

// CookieName is the session cookie name.
const CookieName = "amir_session"

// CookieValue builds the Set-Cookie value attributes.
func CookieValue(token string, ttl time.Duration, secure bool) string {
	return fmt.Sprintf("%s=%s; Path=/; HttpOnly; SameSite=Strict; Max-Age=%d%s",
		CookieName, token, int(ttl.Seconds()), boolAttr(secure))
}

func boolAttr(secure bool) string {
	if secure {
		return "; Secure"
	}
	return ""
}
