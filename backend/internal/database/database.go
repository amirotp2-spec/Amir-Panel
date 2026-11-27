// Package database opens the SQL connection, provides a small dialect-aware
// helper layer and runs embedded schema migrations.
package database

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	_ "github.com/lib/pq"
	_ "modernc.org/sqlite"
)

// DB wraps sql.DB with dialect helpers so call-sites can always write
// queries with "?" placeholders.
type DB struct {
	SQL    *sql.DB
	Driver string
}

// Open connects to the given database. driver is "sqlite" or "postgres".
func Open(driver, dsn string) (*DB, error) {
	switch driver {
	case "sqlite", "sqlite3":
		d, err := sql.Open("sqlite", dsn)
		if err != nil {
			return nil, err
		}
		// WAL mode gives better concurrent read behaviour.
		for _, pragma := range []string{"PRAGMA journal_mode=WAL;", "PRAGMA busy_timeout=5000;", "PRAGMA foreign_keys=ON;"} {
			if _, err := d.Exec(pragma); err != nil {
				d.Close()
				return nil, err
			}
		}
		d.SetMaxOpenConns(1) // sqlite: single writer, avoids busy errors
		return &DB{SQL: d, Driver: "sqlite"}, nil
	case "postgres", "postgresql":
		d, err := sql.Open("postgres", dsn)
		if err != nil {
			return nil, err
		}
		d.SetMaxOpenConns(20)
		if err := d.Ping(); err != nil {
			d.Close()
			return nil, err
		}
		return &DB{SQL: d, Driver: "postgres"}, nil
	default:
		return nil, fmt.Errorf("unsupported database driver %q (use sqlite or postgres)", driver)
	}
}

// Close closes the underlying connection pool.
func (d *DB) Close() error { return d.SQL.Close() }

// Rebind converts "?" placeholders to postgres "$n" form when needed.
func (d *DB) Rebind(q string) string {
	if d.Driver != "postgres" {
		return q
	}
	var b strings.Builder
	n := 0
	inStr := false
	for i := 0; i < len(q); i++ {
		c := q[i]
		if c == '\'' {
			inStr = !inStr
		}
		if c == '?' && !inStr {
			n++
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(n))
		} else {
			b.WriteByte(c)
		}
	}
	return b.String()
}

// Exec runs a statement.
func (d *DB) Exec(ctx context.Context, q string, args ...any) (sql.Result, error) {
	return d.SQL.ExecContext(ctx, d.Rebind(q), args...)
}

// Query runs a query.
func (d *DB) Query(ctx context.Context, q string, args ...any) (*sql.Rows, error) {
	return d.SQL.QueryContext(ctx, d.Rebind(q), args...)
}

// QueryRow returns a single row.
func (d *DB) QueryRow(ctx context.Context, q string, args ...any) *sql.Row {
	return d.SQL.QueryRowContext(ctx, d.Rebind(q), args...)
}

// Get scans a single row into dest (a slice of pointers).
func (d *DB) Get(ctx context.Context, q string, dest []any, args ...any) error {
	return d.QueryRow(ctx, q, args...).Scan(dest...)
}

// Insert runs an INSERT and returns the generated primary key id.
// The query must insert into a table whose PK column is "id".
func (d *DB) Insert(ctx context.Context, q string, args ...any) (int64, error) {
	if d.Driver == "postgres" {
		var id int64
		if err := d.QueryRow(ctx, q+" RETURNING id", args...).Scan(&id); err != nil {
			return 0, err
		}
		return id, nil
	}
	res, err := d.Exec(ctx, q, args...)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// WithTx runs fn inside a transaction.
func (d *DB) WithTx(ctx context.Context, fn func(tx *Tx) error) error {
	raw, err := d.SQL.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	tx := &Tx{tx: raw, d: d}
	if err := fn(tx); err != nil {
		_ = raw.Rollback()
		return err
	}
	return raw.Commit()
}

// Tx is a transaction handle with the same dialect helpers.
type Tx struct {
	tx *sql.Tx
	d  *DB
}

func (t *Tx) Exec(ctx context.Context, q string, args ...any) (sql.Result, error) {
	return t.tx.ExecContext(ctx, t.d.Rebind(q), args...)
}

func (t *Tx) Query(ctx context.Context, q string, args ...any) (*sql.Rows, error) {
	return t.tx.QueryContext(ctx, t.d.Rebind(q), args...)
}

func (t *Tx) QueryRow(ctx context.Context, q string, args ...any) *sql.Row {
	return t.tx.QueryRowContext(ctx, t.d.Rebind(q), args...)
}

// nowFn is indirected for tests.
var nowFn = time.Now

func nowUTC() time.Time { return nowFn().UTC() }
