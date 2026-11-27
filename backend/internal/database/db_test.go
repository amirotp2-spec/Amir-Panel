package database

import (
	"context"
	"path/filepath"
	"testing"
)

func openMigrated(t *testing.T) *DB {
	t.Helper()
	db, err := Open("sqlite", filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestMigrationsAreIdempotent(t *testing.T) {
	db := openMigrated(t)
	ctx := context.Background()
	if err := Migrate(db); err != nil {
		t.Fatalf("second migrate should be a no-op: %v", err)
	}
	v, err := CurrentVersion(db)
	if err != nil {
		t.Fatalf("current version: %v", err)
	}
	if v == "0000" {
		t.Fatal("no migration recorded")
	}
	var count int
	if err := db.Get(ctx, `SELECT COUNT(*) FROM schema_migrations`, []any{&count}); err != nil {
		t.Fatal(err)
	}
	if count != len(migrations) {
		t.Fatalf("expected %d migrations, recorded %d", len(migrations), count)
	}
}

func TestForeignKeysCascade(t *testing.T) {
	db := openMigrated(t)
	ctx := context.Background()
	nodeID, err := db.Insert(ctx, `INSERT INTO nodes (name, address) VALUES ('n', '127.0.0.1')`)
	if err != nil {
		t.Fatal(err)
	}
	inID, err := db.Insert(ctx,
		`INSERT INTO inbounds (node_id, name, tag, protocol, port) VALUES (?, 'i', 'tag1', 'vless', 10001)`, nodeID)
	if err != nil {
		t.Fatal(err)
	}
	clID, err := db.Insert(ctx,
		`INSERT INTO clients (inbound_id, name, email, uuid) VALUES (?, 'c', 'a@p', '11111111-2222-3333-4444-555555555555')`, inID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Insert(ctx, `INSERT INTO subscriptions (client_id, token) VALUES (?, 'tok-0123456789abcdef')`, clID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `DELETE FROM inbounds WHERE id = ?`, inID); err != nil {
		t.Fatal(err)
	}
	var count int
	_ = db.Get(ctx, `SELECT COUNT(*) FROM clients`, []any{&count})
	if count != 0 {
		t.Fatal("clients should cascade-delete with inbound")
	}
	_ = db.Get(ctx, `SELECT COUNT(*) FROM subscriptions`, []any{&count})
	if count != 0 {
		t.Fatal("subscriptions should cascade-delete with client")
	}
}

func TestUniqueConstraints(t *testing.T) {
	db := openMigrated(t)
	ctx := context.Background()
	if _, err := db.Insert(ctx, `INSERT INTO admins (username, password_hash) VALUES ('amir', 'x')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Insert(ctx, `INSERT INTO admins (username, password_hash) VALUES ('amir', 'y')`); err == nil {
		t.Fatal("duplicate username must be rejected")
	}
	nodeID, _ := db.Insert(ctx, `INSERT INTO nodes (name, address) VALUES ('n', '127.0.0.1')`)
	inID, _ := db.Insert(ctx,
		`INSERT INTO inbounds (node_id, name, tag, protocol, port) VALUES (?, 'i', 'tagu', 'vless', 10002)`, nodeID)
	if _, err := db.Insert(ctx, `INSERT INTO clients (inbound_id, name, email, uuid) VALUES (?, 'c', 'dup@p', 'u1')`, inID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Insert(ctx, `INSERT INTO clients (inbound_id, name, email, uuid) VALUES (?, 'c2', 'dup@p', 'u2')`, inID); err == nil {
		t.Fatal("duplicate client email must be rejected")
	}
}

func TestTrafficDailyUpsert(t *testing.T) {
	db := openMigrated(t)
	ctx := context.Background()
	nodeID, _ := db.Insert(ctx, `INSERT INTO nodes (name, address) VALUES ('n', '127.0.0.1')`)
	inID, _ := db.Insert(ctx,
		`INSERT INTO inbounds (node_id, name, tag, protocol, port) VALUES (?, 'i', 'tag1', 'vless', 10001)`, nodeID)
	clID, _ := db.Insert(ctx,
		`INSERT INTO clients (inbound_id, name, email, uuid) VALUES (?, 'c', 'a@p', '11111111-2222-3333-4444-555555555555')`, inID)

	for _, delta := range []int64{100, 250} {
		if _, err := db.Exec(ctx,
			`INSERT INTO traffic_daily (client_id, day, up, down) VALUES (?, '2026-01-01', ?, 0)
			 ON CONFLICT(client_id, day) DO UPDATE SET up = up + excluded.up`, clID, delta); err != nil {
			t.Fatalf("upsert: %v", err)
		}
	}
	var up int64
	if err := db.Get(ctx, `SELECT up FROM traffic_daily WHERE client_id = ? AND day = '2026-01-01'`, []any{&up}, clID); err != nil {
		t.Fatal(err)
	}
	if up != 350 {
		t.Fatalf("upsert sum wrong: %d", up)
	}
}

func TestPostgresRebind(t *testing.T) {
	db := &DB{Driver: "postgres"}
	got := db.Rebind("SELECT * FROM t WHERE a = ? AND b = 'q?r' AND c = ?")
	want := "SELECT * FROM t WHERE a = $1 AND b = 'q?r' AND c = $2"
	if got != want {
		t.Fatalf("rebind: got %s want %s", got, want)
	}
	sqlDB := &DB{Driver: "sqlite"}
	if sqlDB.Rebind("a = ?") != "a = ?" {
		t.Fatal("sqlite queries must stay unchanged")
	}
}
