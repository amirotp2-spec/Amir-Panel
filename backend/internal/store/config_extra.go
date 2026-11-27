package store

import (
	"context"
	"database/sql"
	"time"

	"amirpanel/internal/models"
)

// --- outbounds -----------------------------------------------------------

// CreateOutbound inserts an outbound definition.
func (s *Store) CreateOutbound(ctx context.Context, o *models.Outbound) (int64, error) {
	return s.DB.Insert(ctx,
		`INSERT INTO outbounds (node_id, tag, protocol, settings_json, stream_json, enabled, sort)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		o.NodeID, o.Tag, o.Protocol, o.SettingsJSON, o.StreamJSON, o.Enabled, o.Sort)
}

// ListOutbounds returns outbounds, optionally filtered by node.
func (s *Store) ListOutbounds(ctx context.Context, nodeID int64) ([]models.Outbound, error) {
	q := `SELECT id, node_id, tag, protocol, settings_json, stream_json, enabled, sort, created_at FROM outbounds`
	var args []any
	if nodeID > 0 {
		q += ` WHERE node_id = ?`
		args = append(args, nodeID)
	}
	q += ` ORDER BY sort, id`
	rows, err := s.DB.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Outbound
	for rows.Next() {
		var o models.Outbound
		if err := rows.Scan(&o.ID, &o.NodeID, &o.Tag, &o.Protocol, &o.SettingsJSON, &o.StreamJSON,
			&o.Enabled, &o.Sort, &o.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// GetOutbound fetches one outbound.
func (s *Store) GetOutbound(ctx context.Context, id int64) (*models.Outbound, error) {
	var o models.Outbound
	err := s.DB.QueryRow(ctx,
		`SELECT id, node_id, tag, protocol, settings_json, stream_json, enabled, sort, created_at FROM outbounds WHERE id = ?`, id).
		Scan(&o.ID, &o.NodeID, &o.Tag, &o.Protocol, &o.SettingsJSON, &o.StreamJSON, &o.Enabled, &o.Sort, &o.CreatedAt)
	if err != nil {
		return nil, mapNoRows(err)
	}
	return &o, nil
}

// UpdateOutbound modifies an outbound.
func (s *Store) UpdateOutbound(ctx context.Context, o *models.Outbound) error {
	_, err := s.DB.Exec(ctx,
		`UPDATE outbounds SET tag = ?, protocol = ?, settings_json = ?, stream_json = ?, enabled = ?, sort = ? WHERE id = ?`,
		o.Tag, o.Protocol, o.SettingsJSON, o.StreamJSON, o.Enabled, o.Sort, o.ID)
	return err
}

// DeleteOutbound removes an outbound.
func (s *Store) DeleteOutbound(ctx context.Context, id int64) error {
	_, err := s.DB.Exec(ctx, `DELETE FROM outbounds WHERE id = ?`, id)
	return err
}

// --- routing rules -------------------------------------------------------

// CreateRule inserts a routing rule.
func (s *Store) CreateRule(ctx context.Context, r *models.RoutingRule) (int64, error) {
	return s.DB.Insert(ctx,
		`INSERT INTO routing_rules (node_id, priority, outbound_tag, domains_json, ips_json, protocol_json, inbound_tag, port, network, enabled)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		r.NodeID, r.Priority, r.OutboundTag, r.DomainsJSON, r.IPsJSON, r.ProtocolJSON, r.InboundTag, r.Port, r.Network, r.Enabled)
}

// ListRules returns routing rules, optionally filtered by node, ordered by priority.
func (s *Store) ListRules(ctx context.Context, nodeID int64) ([]models.RoutingRule, error) {
	q := `SELECT id, node_id, priority, outbound_tag, domains_json, ips_json, protocol_json, inbound_tag, port, network, enabled FROM routing_rules`
	var args []any
	if nodeID > 0 {
		q += ` WHERE node_id = ?`
		args = append(args, nodeID)
	}
	q += ` ORDER BY priority, id`
	rows, err := s.DB.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.RoutingRule
	for rows.Next() {
		var r models.RoutingRule
		if err := rows.Scan(&r.ID, &r.NodeID, &r.Priority, &r.OutboundTag, &r.DomainsJSON, &r.IPsJSON,
			&r.ProtocolJSON, &r.InboundTag, &r.Port, &r.Network, &r.Enabled); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// GetRule fetches one routing rule.
func (s *Store) GetRule(ctx context.Context, id int64) (*models.RoutingRule, error) {
	var r models.RoutingRule
	err := s.DB.QueryRow(ctx,
		`SELECT id, node_id, priority, outbound_tag, domains_json, ips_json, protocol_json, inbound_tag, port, network, enabled
		 FROM routing_rules WHERE id = ?`, id).
		Scan(&r.ID, &r.NodeID, &r.Priority, &r.OutboundTag, &r.DomainsJSON, &r.IPsJSON,
			&r.ProtocolJSON, &r.InboundTag, &r.Port, &r.Network, &r.Enabled)
	if err != nil {
		return nil, mapNoRows(err)
	}
	return &r, nil
}

// UpdateRule modifies a routing rule.
func (s *Store) UpdateRule(ctx context.Context, r *models.RoutingRule) error {
	_, err := s.DB.Exec(ctx,
		`UPDATE routing_rules SET priority = ?, outbound_tag = ?, domains_json = ?, ips_json = ?, protocol_json = ?,
		 inbound_tag = ?, port = ?, network = ?, enabled = ? WHERE id = ?`,
		r.Priority, r.OutboundTag, r.DomainsJSON, r.IPsJSON, r.ProtocolJSON, r.InboundTag, r.Port, r.Network, r.Enabled, r.ID)
	return err
}

// DeleteRule removes a routing rule.
func (s *Store) DeleteRule(ctx context.Context, id int64) error {
	_, err := s.DB.Exec(ctx, `DELETE FROM routing_rules WHERE id = ?`, id)
	return err
}

// --- backups -------------------------------------------------------------

// SaveBackup records a backup archive in the database.
func (s *Store) SaveBackup(ctx context.Context, filename string, size int64, note, schemaVersion string) (int64, error) {
	return s.DB.Insert(ctx,
		`INSERT INTO backups (filename, size_bytes, note, schema_version) VALUES (?, ?, ?, ?)`,
		filename, size, note, schemaVersion)
}

// ListBackups returns recorded backups.
func (s *Store) ListBackups(ctx context.Context) ([]models.Backup, error) {
	rows, err := s.DB.Query(ctx,
		`SELECT id, filename, size_bytes, note, schema_version, created_at FROM backups ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Backup
	for rows.Next() {
		var b models.Backup
		if err := rows.Scan(&b.ID, &b.Filename, &b.SizeBytes, &b.Note, &b.SchemaVersion, &b.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// GetBackup fetches one backup record by id.
func (s *Store) GetBackup(ctx context.Context, id int64) (*models.Backup, error) {
	var b models.Backup
	err := s.DB.QueryRow(ctx,
		`SELECT id, filename, size_bytes, note, schema_version, created_at FROM backups WHERE id = ?`, id).
		Scan(&b.ID, &b.Filename, &b.SizeBytes, &b.Note, &b.SchemaVersion, &b.CreatedAt)
	if err != nil {
		return nil, mapNoRows(err)
	}
	return &b, nil
}

// DeleteBackup removes the record; the caller deletes the file.
func (s *Store) DeleteBackup(ctx context.Context, id int64) error {
	_, err := s.DB.Exec(ctx, `DELETE FROM backups WHERE id = ?`, id)
	return err
}

// Dashboard summary structures -------------------------------------------

// Dashboard is the aggregated dashboard payload.
type Dashboard struct {
	NodesTotal       int64           `json:"nodes_total"`
	NodesOnline      int64           `json:"nodes_online"`
	NodesOffline     int64           `json:"nodes_offline"`
	ClientsTotal     int64           `json:"clients_total"`
	ClientsActive    int64           `json:"clients_active"`
	ClientsExpired   int64           `json:"clients_expired"`
	ClientsDisabled  int64           `json:"clients_disabled"`
	ClientsQuota     int64           `json:"clients_quota"`
	TotalUp          int64           `json:"total_up"`
	TotalDown        int64           `json:"total_down"`
	TodayUp          int64           `json:"today_up"`
	TodayDown        int64           `json:"today_down"`
	Conns            int64           `json:"active_connections"`
	ConnsKnown       bool            `json:"conns_known"`
	RecentActivity   []models.AuditLog `json:"recent_activity"`
	NodeHealth       []models.Node   `json:"node_health"`
	ExpiringSoon     []models.Client `json:"expiring_soon"`
	Series           []TrafficPoint  `json:"series"`
	CPU              *float64        `json:"cpu_percent"`
	RAM              *float64        `json:"ram_percent"`
}

// ClientCounts computes per-status client counts in one query.
func (s *Store) ClientCounts(ctx context.Context, nodeID int64) (total, active, expired, disabled, quota int64, err error) {
	now := time.Now().UTC().Format("2006-01-02T15:04:05Z07:00")
	q := `SELECT
		COUNT(*),
		SUM(CASE WHEN c.enabled = TRUE AND (c.expires_at IS NULL OR c.expires_at >= ?)
			AND (c.traffic_limit = 0 OR (c.used_up + c.used_down) < c.traffic_limit) THEN 1 ELSE 0 END),
		SUM(CASE WHEN c.expires_at IS NOT NULL AND c.expires_at < ? THEN 1 ELSE 0 END),
		SUM(CASE WHEN c.enabled = FALSE THEN 1 ELSE 0 END),
		SUM(CASE WHEN c.traffic_limit > 0 AND (c.used_up + c.used_down) >= c.traffic_limit AND c.enabled = TRUE
			AND (c.expires_at IS NULL OR c.expires_at >= ?) THEN 1 ELSE 0 END)
	FROM clients c JOIN inbounds i ON i.id = c.inbound_id`
	var args []any
	args = append(args, now, now, now)
	if nodeID > 0 {
		q += ` WHERE i.node_id = ?`
		args = append(args, nodeID)
	}
	var activeN, expiredN, disabledN, quotaN sql.NullInt64
	err = s.DB.Get(ctx, q, []any{&total, &activeN, &expiredN, &disabledN, &quotaN}, args...)
	if err == nil {
		active, expired, disabled, quota = activeN.Int64, expiredN.Int64, disabledN.Int64, quotaN.Int64
	}
	return
}

// NodeCounts computes node totals/online/offline.
func (s *Store) NodeCounts(ctx context.Context, nodeID int64) (total, online, offline int64, err error) {
	q := `SELECT COUNT(*), SUM(CASE WHEN status = 'online' THEN 1 ELSE 0 END), SUM(CASE WHEN status = 'offline' OR status = 'unknown' THEN 1 ELSE 0 END) FROM nodes`
	var args []any
	if nodeID > 0 {
		q += ` WHERE id = ?`
		args = append(args, nodeID)
	}
	var onN, offN sql.NullInt64
	err = s.DB.Get(ctx, q, []any{&total, &onN, &offN}, args...)
	if err == nil {
		online, offline = onN.Int64, offN.Int64
	}
	return
}

// ExpiringSoon returns enabled clients expiring within days.
func (s *Store) ExpiringSoon(ctx context.Context, nodeID int64, days int) ([]models.Client, error) {
	limit := time.Now().UTC().Add(time.Duration(days) * 24 * time.Hour)
	q := `SELECT ` + joinedClientCols + ` FROM clients c JOIN inbounds i ON i.id = c.inbound_id
	      WHERE c.enabled = TRUE AND c.expires_at IS NOT NULL AND c.expires_at < ?`
	var args []any
	args = append(args, limit)
	if nodeID > 0 {
		q += ` AND i.node_id = ?`
		args = append(args, nodeID)
	}
	q += ` ORDER BY c.expires_at LIMIT 10`
	rows, err := s.DB.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Client
	for rows.Next() {
		c, err := scanClient(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, rows.Err()
}
