package database

import (
	"context"
	"fmt"
	"strings"
)

// migrations are applied in order. The DDL is written in a portable subset:
// "INTEGER PRIMARY KEY AUTOINCREMENT" is translated to BIGSERIAL on postgres.
var migrations = []string{
	// 001 initial schema
	`CREATE TABLE admins (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		last_login_at TIMESTAMP
	);
	CREATE TABLE sessions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		token_hash TEXT NOT NULL UNIQUE,
		admin_id INTEGER NOT NULL REFERENCES admins(id) ON DELETE CASCADE,
		csrf TEXT NOT NULL,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		expires_at TIMESTAMP NOT NULL,
		last_seen TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		ip TEXT NOT NULL DEFAULT '',
		user_agent TEXT NOT NULL DEFAULT ''
	);
	CREATE TABLE nodes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		address TEXT NOT NULL,
		public_addr TEXT NOT NULL DEFAULT '',
		api_port INTEGER NOT NULL DEFAULT 0,
		api_secure BOOLEAN NOT NULL DEFAULT FALSE,
		enabled BOOLEAN NOT NULL DEFAULT TRUE,
		is_local BOOLEAN NOT NULL DEFAULT FALSE,
		status TEXT NOT NULL DEFAULT 'unknown',
		last_check TIMESTAMP,
		latency_ms INTEGER,
		os_info TEXT NOT NULL DEFAULT '',
		arch TEXT NOT NULL DEFAULT '',
		xray_version TEXT NOT NULL DEFAULT '',
		cpu_percent REAL,
		ram_percent REAL,
		ram_total BIGINT,
		uptime_seconds BIGINT,
		conns INTEGER,
		config_applied BOOLEAN NOT NULL DEFAULT FALSE,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE inbounds (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		node_id INTEGER NOT NULL REFERENCES nodes(id) ON DELETE CASCADE,
		name TEXT NOT NULL,
		tag TEXT NOT NULL,
		protocol TEXT NOT NULL,
		listen TEXT NOT NULL DEFAULT '0.0.0.0',
		port INTEGER NOT NULL,
		network TEXT NOT NULL DEFAULT 'tcp',
		security TEXT NOT NULL DEFAULT 'none',
		sni TEXT NOT NULL DEFAULT '',
		host_header TEXT NOT NULL DEFAULT '',
		path TEXT NOT NULL DEFAULT '',
		service_name TEXT NOT NULL DEFAULT '',
		flow TEXT NOT NULL DEFAULT '',
		cert_file TEXT NOT NULL DEFAULT '',
		key_file TEXT NOT NULL DEFAULT '',
		reality_dest TEXT NOT NULL DEFAULT '',
		reality_private TEXT NOT NULL DEFAULT '',
		reality_short TEXT NOT NULL DEFAULT '',
		sniffing BOOLEAN NOT NULL DEFAULT TRUE,
		enabled BOOLEAN NOT NULL DEFAULT TRUE,
		settings_json TEXT NOT NULL DEFAULT '{}',
		stream_json TEXT NOT NULL DEFAULT '{}',
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(node_id, tag),
		UNIQUE(node_id, port)
	);
	CREATE TABLE clients (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		inbound_id INTEGER NOT NULL REFERENCES inbounds(id) ON DELETE CASCADE,
		name TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,
		uuid TEXT NOT NULL,
		flow TEXT NOT NULL DEFAULT '',
		traffic_limit BIGINT NOT NULL DEFAULT 0,
		used_up BIGINT NOT NULL DEFAULT 0,
		used_down BIGINT NOT NULL DEFAULT 0,
		expires_at TIMESTAMP,
		enabled BOOLEAN NOT NULL DEFAULT TRUE,
		notes TEXT NOT NULL DEFAULT '',
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		last_activity TIMESTAMP
	);
	CREATE TABLE subscriptions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		client_id INTEGER NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
		token TEXT NOT NULL UNIQUE,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		rotated_at TIMESTAMP,
		revoked BOOLEAN NOT NULL DEFAULT FALSE
	);
	CREATE TABLE traffic_daily (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		client_id INTEGER NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
		day TEXT NOT NULL,
		up BIGINT NOT NULL DEFAULT 0,
		down BIGINT NOT NULL DEFAULT 0,
		UNIQUE(client_id, day)
	);
	CREATE TABLE outbounds (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		node_id INTEGER NOT NULL REFERENCES nodes(id) ON DELETE CASCADE,
		tag TEXT NOT NULL,
		protocol TEXT NOT NULL,
		settings_json TEXT NOT NULL DEFAULT '{}',
		stream_json TEXT NOT NULL DEFAULT '{}',
		enabled BOOLEAN NOT NULL DEFAULT TRUE,
		sort INTEGER NOT NULL DEFAULT 0,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(node_id, tag)
	);
	CREATE TABLE routing_rules (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		node_id INTEGER NOT NULL REFERENCES nodes(id) ON DELETE CASCADE,
		priority INTEGER NOT NULL DEFAULT 0,
		outbound_tag TEXT NOT NULL,
		domains_json TEXT NOT NULL DEFAULT '[]',
		ips_json TEXT NOT NULL DEFAULT '[]',
		protocol_json TEXT NOT NULL DEFAULT '[]',
		inbound_tag TEXT NOT NULL DEFAULT '',
		port TEXT NOT NULL DEFAULT '',
		network TEXT NOT NULL DEFAULT '',
		enabled BOOLEAN NOT NULL DEFAULT TRUE
	);
	CREATE TABLE backups (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		filename TEXT NOT NULL UNIQUE,
		size_bytes BIGINT NOT NULL DEFAULT 0,
		note TEXT NOT NULL DEFAULT '',
		schema_version TEXT NOT NULL DEFAULT '',
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE audit_logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ts TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		admin_id INTEGER,
		username TEXT NOT NULL DEFAULT '',
		action TEXT NOT NULL,
		target TEXT NOT NULL DEFAULT '',
		detail TEXT NOT NULL DEFAULT '',
		ip TEXT NOT NULL DEFAULT ''
	);
	CREATE TABLE settings (
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL
	);
	CREATE INDEX idx_inbounds_node ON inbounds(node_id);
	CREATE INDEX idx_clients_inbound ON clients(inbound_id);
	CREATE INDEX idx_sessions_expires ON sessions(expires_at);
	CREATE INDEX idx_traffic_day ON traffic_daily(day);
	CREATE INDEX idx_audit_ts ON audit_logs(ts);
	CREATE INDEX idx_subs_client ON subscriptions(client_id);
	CREATE INDEX idx_outbounds_node ON outbounds(node_id);
	CREATE INDEX idx_routing_node ON routing_rules(node_id);`,
}

// CurrentVersion returns the latest applied migration version.
func CurrentVersion(d *DB) (string, error) {
	var v string
	err := d.QueryRow(context.Background(),
		`SELECT COALESCE(MAX(version), '0000') FROM schema_migrations`).Scan(&v)
	return v, err
}

// Migrate applies all pending migrations. Safe to call on every start.
func Migrate(d *DB) error {
	ctx := context.Background()
	if _, err := d.Exec(ctx,
		`CREATE TABLE IF NOT EXISTS schema_migrations (version TEXT PRIMARY KEY, applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP)`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}
	for i, ddl := range migrations {
		version := fmt.Sprintf("%04d", i+1)
		var one int
		err := d.Get(ctx, `SELECT 1 FROM schema_migrations WHERE version = ?`, []any{&one}, version)
		if err == nil {
			continue // already applied
		}
		if err != nil && !strings.Contains(err.Error(), "no rows") {
			continue // not applied
		}
		if err := d.WithTx(ctx, func(tx *Tx) error {
			for _, stmt := range strings.Split(ddl, ";") {
				stmt = strings.TrimSpace(stmt)
				if stmt == "" {
					continue
				}
				if d.Driver == "postgres" {
					stmt = strings.ReplaceAll(stmt, "INTEGER PRIMARY KEY AUTOINCREMENT", "BIGSERIAL PRIMARY KEY")
				}
				if _, err := tx.Exec(ctx, stmt); err != nil {
					return fmt.Errorf("migration %s statement failed: %w", version, err)
				}
			}
			_, err := tx.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES (?)`, version)
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}
