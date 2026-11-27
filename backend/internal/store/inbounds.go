package store

import (
	"context"
	"time"

	"amirpanel/internal/models"
)

// --- inbounds ------------------------------------------------------------

const inboundCols = `id, node_id, name, tag, protocol, listen, port, network, security, sni,
	host_header, path, service_name, flow, cert_file, key_file, reality_dest, reality_private,
	reality_short, sniffing, enabled, settings_json, stream_json, created_at, updated_at`

func scanInbound(scan func(dest ...any) error) (*models.Inbound, error) {
	var i models.Inbound
	err := scan(&i.ID, &i.NodeID, &i.Name, &i.Tag, &i.Protocol, &i.Listen, &i.Port, &i.Network, &i.Security,
		&i.SNI, &i.HostHeader, &i.Path, &i.ServiceName, &i.Flow, &i.CertFile, &i.KeyFile, &i.RealityDest,
		&i.RealityPriv, &i.RealityShort, &i.Sniffing, &i.Enabled, &i.SettingsJSON, &i.StreamJSON,
		&i.CreatedAt, &i.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &i, nil
}

// CreateInbound inserts an inbound.
func (s *Store) CreateInbound(ctx context.Context, i *models.Inbound) (int64, error) {
	return s.DB.Insert(ctx,
		`INSERT INTO inbounds (node_id, name, tag, protocol, listen, port, network, security, sni,
			host_header, path, service_name, flow, cert_file, key_file, reality_dest, reality_private,
			reality_short, sniffing, enabled, settings_json, stream_json)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		i.NodeID, i.Name, i.Tag, i.Protocol, i.Listen, i.Port, i.Network, i.Security, i.SNI,
		i.HostHeader, i.Path, i.ServiceName, i.Flow, i.CertFile, i.KeyFile, i.RealityDest,
		i.RealityPriv, i.RealityShort, i.Sniffing, i.Enabled, i.SettingsJSON, i.StreamJSON)
}

// ListInbounds returns inbounds, optionally filtered by node.
func (s *Store) ListInbounds(ctx context.Context, nodeID int64) ([]models.Inbound, error) {
	q := `SELECT ` + inboundCols + ` FROM inbounds`
	var args []any
	if nodeID > 0 {
		q += ` WHERE node_id = ?`
		args = append(args, nodeID)
	}
	q += ` ORDER BY port`
	rows, err := s.DB.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Inbound
	for rows.Next() {
		i, err := scanInbound(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, *i)
	}
	return out, rows.Err()
}

// GetInbound fetches one inbound.
func (s *Store) GetInbound(ctx context.Context, id int64) (*models.Inbound, error) {
	i, err := scanInbound(func(dest ...any) error {
		return s.DB.QueryRow(ctx, `SELECT `+inboundCols+` FROM inbounds WHERE id = ?`, id).Scan(dest...)
	})
	return i, mapNoRows(err)
}

// UpdateInbound modifies an inbound.
func (s *Store) UpdateInbound(ctx context.Context, i *models.Inbound) error {
	_, err := s.DB.Exec(ctx,
		`UPDATE inbounds SET name = ?, tag = ?, protocol = ?, listen = ?, port = ?, network = ?, security = ?,
		 sni = ?, host_header = ?, path = ?, service_name = ?, flow = ?, cert_file = ?, key_file = ?,
		 reality_dest = ?, reality_private = ?, reality_short = ?, sniffing = ?, enabled = ?,
		 settings_json = ?, stream_json = ?, updated_at = ? WHERE id = ?`,
		i.Name, i.Tag, i.Protocol, i.Listen, i.Port, i.Network, i.Security, i.SNI, i.HostHeader, i.Path,
		i.ServiceName, i.Flow, i.CertFile, i.KeyFile, i.RealityDest, i.RealityPriv, i.RealityShort,
		i.Sniffing, i.Enabled, i.SettingsJSON, i.StreamJSON, time.Now().UTC(), i.ID)
	return err
}

// DeleteInbound removes an inbound (clients cascade).
func (s *Store) DeleteInbound(ctx context.Context, id int64) error {
	_, err := s.DB.Exec(ctx, `DELETE FROM inbounds WHERE id = ?`, id)
	return err
}

// SetInboundEnabled toggles an inbound.
func (s *Store) SetInboundEnabled(ctx context.Context, id int64, enabled bool) error {
	_, err := s.DB.Exec(ctx, `UPDATE inbounds SET enabled = ?, updated_at = ? WHERE id = ?`,
		enabled, time.Now().UTC(), id)
	return err
}
