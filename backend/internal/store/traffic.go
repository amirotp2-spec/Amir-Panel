package store

import (
	"context"
	"time"

	"amirpanel/internal/database"
)

// AddTrafficDelta credits traffic to a client: lifetime counters on the
// client row plus the daily aggregate used by charts.
func (s *Store) AddTrafficDelta(ctx context.Context, clientID int64, up, down int64) error {
	if up == 0 && down == 0 {
		return nil
	}
	day := time.Now().UTC().Format("2006-01-02")
	return s.DB.WithTx(ctx, func(tx *database.Tx) error {
		if _, err := tx.Exec(ctx,
			`UPDATE clients SET used_up = used_up + ?, used_down = used_down + ?, last_activity = ? WHERE id = ?`,
			up, down, time.Now().UTC(), clientID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx,
			`INSERT INTO traffic_daily (client_id, day, up, down) VALUES (?, ?, ?, ?)
			 ON CONFLICT(client_id, day) DO UPDATE SET up = up + excluded.up, down = down + excluded.down`,
			clientID, day, up, down)
		return err
	})
}

// TrafficPoint is one aggregated traffic bucket.
type TrafficPoint struct {
	Bucket string  `json:"bucket"`
	Up     int64   `json:"up"`
	Down   int64   `json:"down"`
	UpF    float64 `json:"-"`
	DownF  float64 `json:"-"`
}

// TrafficSeries aggregates traffic for the given range.
// range: "daily" (14 days), "weekly" (8 weeks), "monthly" (12 months), "total" (single bucket).
func (s *Store) TrafficSeries(ctx context.Context, rng, bucketFmt string, nodeID int64) ([]TrafficPoint, error) {
	join := ` FROM traffic_daily td JOIN clients c ON c.id = td.client_id JOIN inbounds i ON i.id = c.inbound_id`
	var where string
	var args []any
	if nodeID > 0 {
		where = ` WHERE i.node_id = ? AND td.day >= ?`
		args = append(args, nodeID)
	} else {
		where = ` WHERE td.day >= ?`
	}
	var since string
	switch rng {
	case "weekly":
		since = time.Now().UTC().AddDate(0, 0, -56).Format("2006-01-02")
		bucketFmt = "%Y-%W"
	case "monthly":
		since = time.Now().UTC().AddDate(0, -12, 0).Format("2006-01-02")
		bucketFmt = "%Y-%m"
	default: // daily
		since = time.Now().UTC().AddDate(0, 0, -14).Format("2006-01-02")
		bucketFmt = "%Y-%m-%d"
	}
	args = append(args, since)

	// strftime is sqlite; postgres uses to_char
	var expr string
	if s.DB.Driver == "postgres" {
		switch bucketFmt {
		case "%Y-%W":
			expr = `to_char(td.day::date, 'IYYY-IW')`
		case "%Y-%m":
			expr = `to_char(td.day::date, 'YYYY-MM')`
		default:
			expr = `to_char(td.day::date, 'YYYY-MM-DD')`
		}
	} else {
		expr = `strftime('` + bucketFmt + `', td.day)`
	}
	q := `SELECT ` + expr + ` AS bucket, SUM(td.up), SUM(td.down)` + join + where + ` GROUP BY bucket ORDER BY bucket`
	rows, err := s.DB.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TrafficPoint
	for rows.Next() {
		var p TrafficPoint
		if err := rows.Scan(&p.Bucket, &p.Up, &p.Down); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// Totals returns lifetime up/down traffic sums (optionally per node).
func (s *Store) Totals(ctx context.Context, nodeID int64) (up, down int64, err error) {
	q := `SELECT COALESCE(SUM(c.used_up),0), COALESCE(SUM(c.used_down),0) FROM clients c JOIN inbounds i ON i.id = c.inbound_id`
	var args []any
	if nodeID > 0 {
		q += ` WHERE i.node_id = ?`
		args = append(args, nodeID)
	}
	err = s.DB.Get(ctx, q, []any{&up, &down}, args...)
	return
}

// DayTotals returns up/down for a specific day (optionally per node).
func (s *Store) DayTotals(ctx context.Context, day string, nodeID int64) (up, down int64, err error) {
	q := `SELECT COALESCE(SUM(td.up),0), COALESCE(SUM(td.down),0) FROM traffic_daily td
	      JOIN clients c ON c.id = td.client_id JOIN inbounds i ON i.id = c.inbound_id WHERE td.day = ?`
	var args []any
	args = append(args, day)
	if nodeID > 0 {
		q += ` AND i.node_id = ?`
		args = append(args, nodeID)
	}
	err = s.DB.Get(ctx, q, []any{&up, &down}, args...)
	return
}

// TopClients returns the busiest clients in the window.
func (s *Store) TopClients(ctx context.Context, since string, nodeID int64, limit int) ([]map[string]any, error) {
	if limit <= 0 {
		limit = 10
	}
	q := `SELECT c.id, c.name, c.email, SUM(td.up), SUM(td.down)
	      FROM traffic_daily td JOIN clients c ON c.id = td.client_id JOIN inbounds i ON i.id = c.inbound_id
	      WHERE td.day >= ?`
	var args []any
	args = append(args, since)
	if nodeID > 0 {
		q += ` AND i.node_id = ?`
		args = append(args, nodeID)
	}
	q += ` GROUP BY c.id, c.name, c.email ORDER BY SUM(td.up) + SUM(td.down) DESC LIMIT ?`
	args = append(args, limit)
	rows, err := s.DB.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []map[string]any
	for rows.Next() {
		var id int64
		var name, email string
		var up, down int64
		if err := rows.Scan(&id, &name, &email, &up, &down); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{"id": id, "name": name, "email": email, "up": up, "down": down})
	}
	return out, rows.Err()
}

// InboundTotals aggregates lifetime traffic per inbound (optionally per node).
func (s *Store) InboundTotals(ctx context.Context, nodeID int64) ([]map[string]any, error) {
	q := `SELECT i.id, i.name, i.tag, i.protocol, COALESCE(SUM(c.used_up),0), COALESCE(SUM(c.used_down),0)
	      FROM inbounds i LEFT JOIN clients c ON c.inbound_id = i.id`
	var args []any
	if nodeID > 0 {
		q += ` WHERE i.node_id = ?`
		args = append(args, nodeID)
	}
	q += ` GROUP BY i.id, i.name, i.tag, i.protocol ORDER BY i.port`
	rows, err := s.DB.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []map[string]any
	for rows.Next() {
		var id int64
		var name, tag, protocol string
		var up, down int64
		if err := rows.Scan(&id, &name, &tag, &protocol, &up, &down); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{"id": id, "name": name, "tag": tag, "protocol": protocol, "up": up, "down": down})
	}
	return out, rows.Err()
}
