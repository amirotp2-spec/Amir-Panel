package auth

import (
	"context"
	"net"
	"net/http"
	"sync"
	"time"

	"amirpanel/internal/models"
)

type ctxKey int

const (
	ctxAdmin ctxKey = iota
	ctxSession
	ctxIP
)

// AdminID returns the authenticated administrator id from the context.
func AdminID(ctx context.Context) int64 {
	if v, ok := ctx.Value(ctxAdmin).(int64); ok {
		return v
	}
	return 0
}

// FromContext returns the current session (nil when unauthenticated).
func FromContext(ctx context.Context) *models.SessionRow {
	if v, ok := ctx.Value(ctxSession).(*models.SessionRow); ok {
		return v
	}
	return nil
}

// ClientIP extracts the remote address (no trust in proxy headers unless
// explicitly configured upstream).
func ClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func jsonErr(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(`{"error":` + quote(msg) + `}`))
}

func quote(s string) string {
	// minimal JSON string escaping
	out := make([]byte, 0, len(s)+2)
	out = append(out, '"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '"' || c == '\\' {
			out = append(out, '\\')
		}
		if c < 0x20 {
			out = append(out, '\\', 'u', '0', '0', hexDigits[c>>4], hexDigits[c&0xf])
			continue
		}
		out = append(out, c)
	}
	out = append(out, '"')
	return string(out)
}

const hexDigits = "0123456789abcdef"

// SecurityHeaders sets hardening headers on every response.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-XSS-Protection", "0")
		h.Set("Content-Security-Policy",
			"default-src 'self'; img-src 'self' data: blob:; style-src 'self' 'unsafe-inline'; "+
				"script-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
		next.ServeHTTP(w, r)
	})
}

// RequireAuth validates the session cookie and injects admin+session into
// the request context. Returns 401 on failure.
func RequireAuth(m *SessionManager, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(CookieName)
		if err != nil || c.Value == "" {
			jsonErr(w, http.StatusUnauthorized, "authentication required")
			return
		}
		s, err := m.Validate(r.Context(), c.Value)
		if err != nil {
			jsonErr(w, http.StatusUnauthorized, "session invalid or expired")
			return
		}
		ctx := context.WithValue(r.Context(), ctxSession, s)
		ctx = context.WithValue(ctx, ctxAdmin, s.AdminID)
		ctx = context.WithValue(ctx, ctxIP, ClientIP(r))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireCSRF enforces the X-CSRF-Token header on state changing requests.
func RequireCSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch || r.Method == http.MethodDelete {
			s := FromContext(r.Context())
			if s == nil || r.Header.Get("X-CSRF-Token") == "" || r.Header.Get("X-CSRF-Token") != s.CSRF {
				jsonErr(w, http.StatusForbidden, "missing or invalid CSRF token")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// --- rate limiting -------------------------------------------------------

type bucket struct {
	tokens float64
	last   time.Time
}

// RateLimiter is a per-key token bucket limiter (memory only).
type RateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket
	rate    float64 // tokens per second
	burst   float64
}

// NewRateLimiter creates a limiter allowing burst events and rate refill.
func NewRateLimiter(perMinute int, burst int) *RateLimiter {
	return &RateLimiter{
		buckets: make(map[string]*bucket),
		rate:    float64(perMinute) / 60.0,
		burst:   float64(burst),
	}
}

// Allow reports whether key may proceed, consuming one token.
func (l *RateLimiter) Allow(key string) bool {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	b, ok := l.buckets[key]
	if !ok {
		l.buckets[key] = &bucket{tokens: l.burst - 1, last: now}
		return true
	}
	b.tokens += now.Sub(b.last).Seconds() * l.rate
	if b.tokens > l.burst {
		b.tokens = l.burst
	}
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// Cleanup removes stale buckets older than maxAge.
func (l *RateLimiter) Cleanup(maxAge time.Duration) {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	for k, b := range l.buckets {
		if now.Sub(b.last) > maxAge {
			delete(l.buckets, k)
		}
	}
}

// RateLimit middleware keyed by client IP (optionally + custom suffix).
func RateLimit(l *RateLimiter, next http.Handler) http.Handler {
	go func() {
		for range time.Tick(10 * time.Minute) {
			l.Cleanup(30 * time.Minute)
		}
	}()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !l.Allow(ClientIP(r)) {
			w.Header().Set("Retry-After", "60")
			jsonErr(w, http.StatusTooManyRequests, "too many requests, try again later")
			return
		}
		next.ServeHTTP(w, r)
	})
}
