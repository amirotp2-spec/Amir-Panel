package auth

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"amirpanel/internal/database"
)

func testDB(t *testing.T) *database.DB {
	t.Helper()
	dir := t.TempDir()
	db, err := database.Open("sqlite", filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestPasswordHashVerify(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if hash == "" || len(hash) < 60 {
		t.Fatalf("hash looks too short: %s", hash)
	}
	ok, err := VerifyPassword("correct horse battery staple", hash)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if !ok {
		t.Fatal("correct password rejected")
	}
	ok, _ = VerifyPassword("wrong password", hash)
	if ok {
		t.Fatal("wrong password accepted")
	}
	// every hash must be unique (random salt)
	hash2, _ := HashPassword("correct horse battery staple")
	if hash2 == hash {
		t.Fatal("two hashes of the same password are identical")
	}
}

func TestPasswordRejectsMalformedHash(t *testing.T) {
	for _, bad := range []string{"", "plain", "$bcrypt$aaa$bbb$ccc"} {
		if _, err := VerifyPassword("x", bad); err == nil {
			t.Fatalf("malformed hash %q accepted", bad)
		}
	}
}

func TestSessionLifecycle(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()

	id, err := db.Insert(ctx, `INSERT INTO admins (username, password_hash) VALUES ('admin', 'x')`)
	if err != nil {
		t.Fatalf("seed admin: %v", err)
	}
	m := NewSessionManager(db, time.Hour)

	token, csrf, err := m.Create(ctx, id, "1.2.3.4", "test-agent")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	if len(token) < 32 || len(csrf) < 32 {
		t.Fatal("session tokens too short")
	}
	sess, err := m.Validate(ctx, token)
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if sess.AdminID != id || sess.CSRF != csrf {
		t.Fatal("session fields mismatch")
	}
	if _, err := m.Validate(ctx, "bogus-token"); err == nil {
		t.Fatal("bogus token accepted")
	}
	if err := m.Destroy(ctx, token); err != nil {
		t.Fatalf("destroy: %v", err)
	}
	if _, err := m.Validate(ctx, token); err == nil {
		t.Fatal("destroyed session still valid")
	}
}

func TestSessionExpiry(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	id, _ := db.Insert(ctx, `INSERT INTO admins (username, password_hash) VALUES ('admin', 'x')`)
	m := NewSessionManager(db, 1*time.Second)
	token, _, err := m.Create(ctx, id, "", "")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	time.Sleep(1100 * time.Millisecond)
	if _, err := m.Validate(ctx, token); err == nil {
		t.Fatal("expired session still valid")
	}
	// expired rows must be purged
	if err := m.Purge(ctx); err != nil {
		t.Fatalf("purge: %v", err)
	}
	var count int
	if err := db.Get(ctx, `SELECT COUNT(*) FROM sessions`, []any{&count}); err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 0 {
		t.Fatalf("expired sessions not purged: %d left", count)
	}
}

func TestRateLimiter(t *testing.T) {
	l := NewRateLimiter(1, 3) // burst 3, refill 1/min
	for i := 0; i < 3; i++ {
		if !l.Allow("ip1") {
			t.Fatalf("request %d denied within burst", i)
		}
	}
	if l.Allow("ip1") {
		t.Fatal("burst exceeded without denial")
	}
	if !l.Allow("ip2") {
		t.Fatal("second IP should have its own bucket")
	}
}
