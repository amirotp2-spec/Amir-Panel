package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"amirpanel/internal/database"
	"amirpanel/internal/models"
)

// --- clients -------------------------------------------------------------

const clientCols = `id, inbound_id, name, email, uuid, flow, traffic_limit, used_up, used_down,
	expires_at, enabled, notes, created_at, updated_at, last_activity`

func scanClient(scan func(dest ...any) error) (*models.Client, error) {
	var c models.Client
	var expires, lastAct sql.NullTime
	err := scan(&c.ID, &c.InboundID, &c.Name, &c.Email, &c.UUID, &c.Flow, &c.TrafficLimit, &c.UsedUp,
		&c.UsedDown, &expires, &c.Enabled, &c.Notes, &c.CreatedAt, &c.UpdatedAt, &lastAct)
	if err != nil {
		return nil, err
	}
	if expires.Valid {
		c.ExpiresAt = &expires.Time
	}
	if lastAct.Valid {
		c.LastActivity = &lastAct.Time
	}
	return &c, nil
}

// CreateClient inserts a client; email must be globally unique (it is the
// Xray user identity used by the stats API).
func (s *Store) CreateClient(ctx context.Context, c *models.Client) (int64, error) {
	return s.DB.Insert(ctx,
		`INSERT INTO clients (inbound_id, name, email, uuid, flow, traffic_limit, expires_at, enabled, notes)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.InboundID, c.Name, c.Email, c.UUID, c.Flow, c.TrafficLimit, c.ExpiresAt, c.Enabled, c.Notes)
}

// ClientFilter narrows client listings.
type ClientFilter struct {
	NodeID    int64
	InboundID int64
	Search    string
}

// ListClients returns clients matching the filter.
func (s *Store) ListClients(ctx context.Context, f ClientFilter) ([]models.Client, error) {
	q := `SELECT ` + joinedClientCols + ` FROM clients c JOIN inbounds i ON i.id = c.inbound_id`
	var args []any
	var where []string
	if f.NodeID > 0 {
		where = append(where, `i.node_id = ?`)
		args = append(args, f.NodeID)
	}
	if f.InboundID > 0 {
		where = append(where, `c.inbound_id = ?`)
		args = append(args, f.InboundID)
	}
	if f.Search != "" {
		where = append(where, `(c.email LIKE ? OR c.name LIKE ?)`)
		args = append(args, "%"+f.Search+"%", "%"+f.Search+"%")
	}
	if len(where) > 0 {
		q += ` WHERE ` + strings.Join(where, " AND ")
	}
	q += ` ORDER BY c.created_at DESC`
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

// joinedClientCols selects client columns with aliases so scanClient can be reused.
const joinedClientCols = `c.id AS id, c.inbound_id AS inbound_id, c.name AS name, c.email AS email,
	c.uuid AS uuid, c.flow AS flow, c.traffic_limit AS traffic_limit, c.used_up AS used_up,
	c.used_down AS used_down, c.expires_at AS expires_at, c.enabled AS enabled, c.notes AS notes,
	c.created_at AS created_at, c.updated_at AS updated_at, c.last_activity AS last_activity`

// GetClient fetches one client.
func (s *Store) GetClient(ctx context.Context, id int64) (*models.Client, error) {
	c, err := scanClient(func(dest ...any) error {
		return s.DB.QueryRow(ctx, `SELECT `+clientCols+` FROM clients WHERE id = ?`, id).Scan(dest...)
	})
	return c, mapNoRows(err)
}

// GetClientByEmail fetches a client by its email identifier.
func (s *Store) GetClientByEmail(ctx context.Context, email string) (*models.Client, error) {
	c, err := scanClient(func(dest ...any) error {
		return s.DB.QueryRow(ctx, `SELECT `+clientCols+` FROM clients WHERE email = ?`, email).Scan(dest...)
	})
	return c, mapNoRows(err)
}

// EmailInUse reports whether the email is already taken by another client id.
func (s *Store) EmailInUse(ctx context.Context, email string, exceptID int64) (bool, error) {
	var one int
	err := s.DB.Get(ctx, `SELECT 1 FROM clients WHERE email = ? AND id <> ?`, []any{&one}, email, exceptID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// UpdateClient modifies a client.
func (s *Store) UpdateClient(ctx context.Context, c *models.Client) error {
	_, err := s.DB.Exec(ctx,
		`UPDATE clients SET inbound_id = ?, name = ?, email = ?, uuid = ?, flow = ?, traffic_limit = ?,
		 expires_at = ?, enabled = ?, notes = ?, updated_at = ? WHERE id = ?`,
		c.InboundID, c.Name, c.Email, c.UUID, c.Flow, c.TrafficLimit, c.ExpiresAt, c.Enabled, c.Notes,
		time.Now().UTC(), c.ID)
	return err
}

// DeleteClient removes a client.
func (s *Store) DeleteClient(ctx context.Context, id int64) error {
	_, err := s.DB.Exec(ctx, `DELETE FROM clients WHERE id = ?`, id)
	return err
}

// SetClientEnabled toggles a client.
func (s *Store) SetClientEnabled(ctx context.Context, id int64, enabled bool) error {
	_, err := s.DB.Exec(ctx, `UPDATE clients SET enabled = ?, updated_at = ? WHERE id = ?`,
		enabled, time.Now().UTC(), id)
	return err
}

// ResetTraffic zeroes used traffic and daily history for a client.
func (s *Store) ResetTraffic(ctx context.Context, id int64) error {
	return s.DB.WithTx(ctx, func(tx *database.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE clients SET used_up = 0, used_down = 0, updated_at = ? WHERE id = ?`,
			time.Now().UTC(), id); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `DELETE FROM traffic_daily WHERE client_id = ?`, id)
		return err
	})
}

// ExtendClientExpiration extends expiry by days (from expiry date if in the future).
func (s *Store) ExtendClientExpiration(ctx context.Context, id int64, days int) error {
	c, err := s.GetClient(ctx, id)
	if err != nil {
		return err
	}
	base := time.Now().UTC()
	if c.ExpiresAt != nil && c.ExpiresAt.After(base) {
		base = *c.ExpiresAt
	}
	newExp := base.Add(time.Duration(days) * 24 * time.Hour)
	_, err = s.DB.Exec(ctx, `UPDATE clients SET expires_at = ?, updated_at = ? WHERE id = ?`,
		newExp, time.Now().UTC(), id)
	return err
}

// ExpiredEnabledClients returns enabled clients whose expiry has passed.
func (s *Store) ExpiredEnabledClients(ctx context.Context) ([]models.Client, error) {
	rows, err := s.DB.Query(ctx,
		`SELECT `+clientCols+` FROM clients WHERE enabled = TRUE AND expires_at IS NOT NULL AND expires_at < ?`,
		time.Now().UTC())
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

// OverQuotaClients returns enabled clients that reached their traffic limit.
func (s *Store) OverQuotaClients(ctx context.Context) ([]models.Client, error) {
	rows, err := s.DB.Query(ctx,
		`SELECT `+clientCols+` FROM clients WHERE enabled = TRUE AND traffic_limit > 0 AND (used_up + used_down) >= traffic_limit`)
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

// --- subscriptions -------------------------------------------------------

// EnsureSubscription creates (or returns) the active subscription of a client.
func (s *Store) EnsureSubscription(ctx context.Context, clientID int64) (*models.Subscription, error) {
	var sub models.Subscription
	err := s.DB.Get(ctx,
		`SELECT id, client_id, token, created_at, rotated_at, revoked FROM subscriptions
		 WHERE client_id = ? AND revoked = FALSE ORDER BY id DESC LIMIT 1`,
		[]any{&sub.ID, &sub.ClientID, &sub.Token, &sub.CreatedAt, &sub.RotatedAt, &sub.Revoked}, clientID)
	if err == nil {
		return &sub, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	token := RandomSubToken()
	id, err := s.DB.Insert(ctx,
		`INSERT INTO subscriptions (client_id, token) VALUES (?, ?)`, clientID, token)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	return &models.Subscription{ID: id, ClientID: clientID, Token: token, CreatedAt: now}, nil
}

// RotateSubscription revokes the old token and issues a new one.
func (s *Store) RotateSubscription(ctx context.Context, subID int64) (*models.Subscription, error) {
	var clientID int64
	if err := s.DB.Get(ctx, `SELECT client_id FROM subscriptions WHERE id = ?`, []any{&clientID}, subID); err != nil {
		return nil, mapNoRows(err)
	}
	token := RandomSubToken()
	return s.replaceSub(ctx, clientID, subID, token)
}

// RotateSubscriptionByToken rotates using the current raw token.
func (s *Store) RotateSubscriptionByToken(ctx context.Context, token string) (*models.Subscription, error) {
	var sub models.Subscription
	if err := s.DB.Get(ctx, `SELECT id, client_id FROM subscriptions WHERE token = ?`,
		[]any{&sub.ID, &sub.ClientID}, token); err != nil {
		return nil, mapNoRows(err)
	}
	newTok := RandomSubToken()
	return s.replaceSub(ctx, sub.ClientID, sub.ID, newTok)
}

func (s *Store) replaceSub(ctx context.Context, clientID, oldID int64, token string) (*models.Subscription, error) {
	var sub models.Subscription
	var newID int64
	err := s.DB.WithTx(ctx, func(tx *database.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE subscriptions SET revoked = TRUE, rotated_at = ? WHERE id = ? AND revoked = FALSE`,
			time.Now().UTC(), oldID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx,
			`INSERT INTO subscriptions (client_id, token) VALUES (?, ?) RETURNING id`, clientID, token).Scan(&newID); err != nil {
			if s.DB.Driver == "postgres" {
				return err
			}
			// sqlite driver: RETURNING unsupported in this path, fall back
			res, e2 := tx.Exec(ctx, `INSERT INTO subscriptions (client_id, token) VALUES (?, ?)`, clientID, token)
			if e2 != nil {
				return e2
			}
			newID, err = res.LastInsertId()
			if err != nil {
				return err
			}
		}
		sub = models.Subscription{ID: newID, ClientID: clientID, Token: token, CreatedAt: time.Now().UTC()}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

// RevokeSubscription disables a subscription token.
func (s *Store) RevokeSubscription(ctx context.Context, subID int64) error {
	_, err := s.DB.Exec(ctx, `UPDATE subscriptions SET revoked = TRUE WHERE id = ?`, subID)
	return err
}

// ListSubscriptions returns all subscriptions with client info attached.
func (s *Store) ListSubscriptions(ctx context.Context) ([]map[string]any, error) {
	rows, err := s.DB.Query(ctx, `
		SELECT sub.id, sub.client_id, sub.token, sub.created_at, sub.rotated_at, sub.revoked,
		       cl.name, cl.email, cl.enabled, cl.traffic_limit, cl.used_up, cl.used_down, cl.expires_at, cl.inbound_id
		FROM subscriptions sub JOIN clients cl ON cl.id = sub.client_id
		ORDER BY sub.created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []map[string]any
	for rows.Next() {
		var id, clientID int64
		var token, name, email string
		var created time.Time
		var rotated sql.NullTime
		var revoked bool
		var clEnabled bool
		var limit, up, down int64
		var inboundID int64
		var expires sql.NullTime
		if err := rows.Scan(&id, &clientID, &token, &created, &rotated, &revoked,
			&name, &email, &clEnabled, &limit, &up, &down, &expires, &inboundID); err != nil {
			return nil, err
		}
		m := map[string]any{
			"id": id, "client_id": clientID, "token": token, "created_at": created, "revoked": revoked,
			"client_name": name, "email": email, "client_enabled": clEnabled,
			"traffic_limit": limit, "used_up": up, "used_down": down, "inbound_id": inboundID,
		}
		if rotated.Valid {
			m["rotated_at"] = rotated.Time
		}
		if expires.Valid {
			m["expires_at"] = expires.Time
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
