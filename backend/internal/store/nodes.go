package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"amirpanel/internal/models"
)

// ErrNotFound is returned when a row does not exist.
var ErrNotFound = errors.New("not found")

func mapNoRows(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// --- nodes ---------------------------------------------------------------

func scanNode(scan func(dest ...any) error) (*models.Node, error) {
	var n models.Node
	var lastCheck sql.NullTime
	var latency sql.NullInt64
	var cpu, ram sql.NullFloat64
	var ramTotal, uptime, conns sql.NullInt64
	err := scan(&n.ID, &n.Name, &n.Address, &n.PublicAddr, &n.APIPort, &n.APISecure, &n.Enabled, &n.IsLocal,
		&n.Status, &lastCheck, &latency, &n.OSInfo, &n.Arch, &n.XrayVersion, &cpu, &ram, &ramTotal,
		&uptime, &conns, &n.ConfigApplied, &n.CreatedAt, &n.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if lastCheck.Valid {
		n.LastCheck = &lastCheck.Time
	}
	if latency.Valid {
		n.LatencyMS = &latency.Int64
	}
	if cpu.Valid {
		n.CPUPercent = &cpu.Float64
	}
	if ram.Valid {
		n.RAMPercent = &ram.Float64
	}
	if ramTotal.Valid {
		n.RAMTotal = &ramTotal.Int64
	}
	if uptime.Valid {
		n.UptimeSeconds = &uptime.Int64
	}
	if conns.Valid {
		n.Conns = &conns.Int64
	}
	return &n, nil
}

const nodeCols = `id, name, address, public_addr, api_port, api_secure, enabled, is_local, status,
	last_check, latency_ms, os_info, arch, xray_version, cpu_percent, ram_percent, ram_total,
	uptime_seconds, conns, config_applied, created_at, updated_at`

// CreateNode registers a new node.
func (s *Store) CreateNode(ctx context.Context, n *models.Node) (int64, error) {
	return s.DB.Insert(ctx,
		`INSERT INTO nodes (name, address, public_addr, api_port, api_secure, enabled, is_local, status)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		n.Name, n.Address, n.PublicAddr, n.APIPort, n.APISecure, n.Enabled, n.IsLocal, "unknown")
}

// ListNodes returns all nodes.
func (s *Store) ListNodes(ctx context.Context) ([]models.Node, error) {
	rows, err := s.DB.Query(ctx, `SELECT ` + nodeCols + ` FROM nodes ORDER BY is_local DESC, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Node
	for rows.Next() {
		n, err := scanNode(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, *n)
	}
	return out, rows.Err()
}

// GetNode fetches one node.
func (s *Store) GetNode(ctx context.Context, id int64) (*models.Node, error) {
	n, err := scanNode(func(dest ...any) error {
		return s.DB.QueryRow(ctx, `SELECT `+nodeCols+` FROM nodes WHERE id = ?`, id).Scan(dest...)
	})
	return n, mapNoRows(err)
}

// LocalNode returns the local node row (is_local = TRUE).
func (s *Store) LocalNode(ctx context.Context) (*models.Node, error) {
	n, err := scanNode(func(dest ...any) error {
		return s.DB.QueryRow(ctx, `SELECT `+nodeCols+` FROM nodes WHERE is_local = TRUE LIMIT 1`).Scan(dest...)
	})
	return n, mapNoRows(err)
}

// UpdateNode modifies the editable fields of a node.
func (s *Store) UpdateNode(ctx context.Context, n *models.Node) error {
	_, err := s.DB.Exec(ctx,
		`UPDATE nodes SET name = ?, address = ?, public_addr = ?, api_port = ?, api_secure = ?, enabled = ?, updated_at = ? WHERE id = ?`,
		n.Name, n.Address, n.PublicAddr, n.APIPort, n.APISecure, n.Enabled, time.Now().UTC(), n.ID)
	return err
}

// DeleteNode removes a node and cascades to inbounds/clients.
func (s *Store) DeleteNode(ctx context.Context, id int64) error {
	_, err := s.DB.Exec(ctx, `DELETE FROM nodes WHERE id = ?`, id)
	return err
}

// SetNodeEnabled toggles a node and resets its status.
func (s *Store) SetNodeEnabled(ctx context.Context, id int64, enabled bool) error {
	status := "unknown"
	if !enabled {
		status = "disabled"
	}
	_, err := s.DB.Exec(ctx, `UPDATE nodes SET enabled = ?, status = ?, updated_at = ? WHERE id = ?`,
		enabled, status, time.Now().UTC(), id)
	return err
}

// SetNodeHealth updates health-check results.
func (s *Store) SetNodeHealth(ctx context.Context, id int64, status string, latencyMS int64, xrayVersion string) error {
	_, err := s.DB.Exec(ctx,
		`UPDATE nodes SET status = ?, latency_ms = ?, last_check = ?, xray_version = ?, updated_at = ? WHERE id = ?`,
		status, latencyMS, time.Now().UTC(), xrayVersion, time.Now().UTC(), id)
	return err
}

// SetNodeRuntime stores live system metrics (local node only in practice).
func (s *Store) SetNodeRuntime(ctx context.Context, id int64, osInfo, arch string, cpu, ram *float64, ramTotal, uptime, conns *int64) error {
	_, err := s.DB.Exec(ctx,
		`UPDATE nodes SET os_info = ?, arch = ?, cpu_percent = ?, ram_percent = ?, ram_total = ?, uptime_seconds = ?, conns = ? WHERE id = ?`,
		osInfo, arch, cpu, ram, ramTotal, uptime, conns, id)
	return err
}

// SetNodeConfigApplied records whether the rendered Xray config was applied.
func (s *Store) SetNodeConfigApplied(ctx context.Context, id int64, applied bool) error {
	_, err := s.DB.Exec(ctx, `UPDATE nodes SET config_applied = ? WHERE id = ?`, applied, id)
	return err
}

// EnabledNodes returns all enabled nodes.
func (s *Store) EnabledNodes(ctx context.Context) ([]models.Node, error) {
	rows, err := s.DB.Query(ctx, `SELECT `+nodeCols+` FROM nodes WHERE enabled = TRUE ORDER BY is_local DESC, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Node
	for rows.Next() {
		n, err := scanNode(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, *n)
	}
	return out, rows.Err()
}
