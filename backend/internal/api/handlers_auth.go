package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"amirpanel/internal/audit"
	"amirpanel/internal/auth"
	"amirpanel/internal/models"
)

// handleSetup creates the first administrator account.
func (s *Server) handleSetup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := Decode(r, &req); err != nil {
		Err(w, 400, err.Error())
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if len(req.Username) < 3 || len(req.Username) > 64 {
		Err(w, 400, "username must be 3-64 characters")
		return
	}
	if len(req.Password) < 8 {
		Err(w, 400, "password must be at least 8 characters")
		return
	}
	exists, err := s.Store.HasAdmin(r.Context())
	if err != nil {
		Err(w, 500, "database error")
		return
	}
	if exists {
		Err(w, 409, "an administrator already exists; initial setup is done")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		Err(w, 500, "failed to hash password")
		return
	}
	id, err := s.Store.CreateAdmin(r.Context(), req.Username, hash)
	if err != nil {
		Err(w, 500, "failed to create administrator")
		return
	}
	ip := auth.ClientIP(r)
	audit.Log(s.Store.DB, id, req.Username, audit.ActionSetup, "admin/"+itoa(id), "initial administrator created", ip)
	s.startSession(w, r, id, req.Username)
}

// handleLogin authenticates an administrator.
func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := Decode(r, &req); err != nil {
		Err(w, 400, err.Error())
		return
	}
	ip := auth.ClientIP(r)
	adminRow, hash, err := s.Store.AdminWithHash(r.Context(), strings.TrimSpace(req.Username))
	if err != nil {
		// uniform response: never reveal whether the username exists
		audit.Log(s.Store.DB, 0, req.Username, audit.ActionLoginFailure, "auth", "unknown username", ip)
		Err(w, 401, "invalid username or password")
		return
	}
	ok, err := auth.VerifyPassword(req.Password, hash)
	if err != nil || !ok {
		audit.Log(s.Store.DB, adminRow.ID, adminRow.Username, audit.ActionLoginFailure, "auth", "wrong password", ip)
		Err(w, 401, "invalid username or password")
		return
	}
	_ = s.Store.UpdateAdminLastLogin(r.Context(), adminRow.ID)
	audit.Log(s.Store.DB, adminRow.ID, adminRow.Username, audit.ActionLoginSuccess, "auth", "login", ip)
	s.startSession(w, r, adminRow.ID, adminRow.Username)
}

func (s *Server) startSession(w http.ResponseWriter, r *http.Request, adminID int64, username string) {
	ip := auth.ClientIP(r)
	token, csrf, err := s.Sessions.Create(r.Context(), adminID, ip, r.UserAgent())
	if err != nil {
		Err(w, 500, "failed to create session")
		return
	}
	ttl := s.Cfg.SessionTTL
	w.Header().Add("Set-Cookie", auth.CookieValue(token, ttl, s.Cfg.CookieSecure))
	JSON(w, 200, map[string]any{
		"admin": models.Admin{ID: adminID, Username: username},
		"csrf":  csrf,
	})
}

// handleMe returns setup state and, when a valid session exists, the admin
// profile. Public so the frontend can decide between login and setup screens.
func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	exists, err := s.Store.HasAdmin(r.Context())
	if err != nil {
		Err(w, 500, "database error")
		return
	}
	resp := map[string]any{"needs_setup": !exists, "admin": nil, "csrf": ""}
	c, err := r.Cookie(auth.CookieName)
	if err == nil && c.Value != "" {
		if sess, err := s.Sessions.Validate(r.Context(), c.Value); err == nil {
			resp["csrf"] = sess.CSRF
			// minimal admin info
			var username string
			if err := s.Store.DB.QueryRow(r.Context(),
				`SELECT username FROM admins WHERE id = ?`, sess.AdminID).Scan(&username); err == nil {
				resp["admin"] = models.Admin{ID: sess.AdminID, Username: username}
			}
		}
	}
	JSON(w, 200, resp)
}

// handleChangePassword verifies the current password and replaces it.
func (s *Server) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Current string `json:"current"`
		New     string `json:"new"`
	}
	if err := Decode(r, &req); err != nil {
		Err(w, 400, err.Error())
		return
	}
	if len(req.New) < 8 {
		Err(w, 400, "password must be at least 8 characters")
		return
	}
	sess := auth.FromContext(r.Context())
	if sess == nil {
		Err(w, 401, "authentication required")
		return
	}
	var username, hash string
	if err := s.Store.DB.QueryRow(r.Context(),
		`SELECT username, password_hash FROM admins WHERE id = ?`, sess.AdminID).
		Scan(&username, &hash); err != nil {
		Err(w, 500, "database error")
		return
	}
	ok, err := auth.VerifyPassword(req.Current, hash)
	if err != nil || !ok {
		Err(w, 403, "current password is wrong")
		return
	}
	newHash, err := auth.HashPassword(req.New)
	if err != nil {
		Err(w, 500, "failed to hash password")
		return
	}
	if err := s.Store.UpdateAdminPassword(r.Context(), sess.AdminID, username, newHash); err != nil {
		Err(w, 500, "failed to update password")
		return
	}
	audit.Log(s.Store.DB, sess.AdminID, username, "auth.password.change", "admin/"+itoa(sess.AdminID),
		"password changed", auth.ClientIP(r))
	JSON(w, 200, map[string]bool{"ok": true})
}

// handleLogout destroys the session.
func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	sess := auth.FromContext(r.Context())
	c, err := r.Cookie(auth.CookieName)
	if err == nil && c.Value != "" {
		_ = s.Sessions.Destroy(r.Context(), c.Value)
	}
	if sess != nil {
		var username string
		_ = s.Store.DB.QueryRow(r.Context(), `SELECT username FROM admins WHERE id = ?`, sess.AdminID).Scan(&username)
		audit.Log(s.Store.DB, sess.AdminID, username, audit.ActionLogout, "auth", "logout", auth.ClientIP(r))
	}
	w.Header().Add("Set-Cookie", auth.CookieValue("", 0, s.Cfg.CookieSecure))
	JSON(w, 200, map[string]bool{"ok": true})
}

// requireAdminUsername returns the current admin username for audit entries.
func (s *Server) adminUsername(r *http.Request) string {
	sess := auth.FromContext(r.Context())
	if sess == nil {
		return ""
	}
	var username string
	_ = s.Store.DB.QueryRow(r.Context(), `SELECT username FROM admins WHERE id = ?`, sess.AdminID).Scan(&username)
	return username
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// parseExpires parses an optional RFC3339 expiry input.
func parseExpires(s string) (*time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		// accept date-only input
		t2, err2 := time.Parse("2006-01-02", s)
		if err2 != nil {
			return nil, errors.New("expires_at must be RFC3339 or YYYY-MM-DD")
		}
		t = t2
	}
	t = t.UTC()
	return &t, nil
}
