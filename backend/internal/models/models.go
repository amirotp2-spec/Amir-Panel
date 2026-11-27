// Package models defines the data structures shared by the store and API layers.
package models

import "time"

// Admin is a panel administrator account.
type Admin struct {
	ID          int64      `json:"id"`
	Username    string     `json:"username"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	LastLoginAt *time.Time `json:"last_login_at"`
}

// SessionRow is a server side session (token itself is never stored raw).
type SessionRow struct {
	ID        int64
	TokenHash string
	CSRF      string
	AdminID   int64
	CreatedAt time.Time
	ExpiresAt time.Time
	LastSeen  time.Time
	IP        string
	UserAgent string
}

// Node is a registered Xray host (local machine or remote server).
type Node struct {
	ID            int64      `json:"id"`
	Name          string     `json:"name"`
	Address       string     `json:"address"`
	PublicAddr    string     `json:"public_addr"`
	APIPort       int        `json:"api_port"`
	APISecure     bool       `json:"api_secure"`
	Enabled       bool       `json:"enabled"`
	IsLocal       bool       `json:"is_local"`
	Status        string     `json:"status"` // online | offline | unknown | disabled
	LastCheck     *time.Time `json:"last_check"`
	LatencyMS     *int64     `json:"latency_ms"`
	OSInfo        string     `json:"os_info"`
	Arch          string     `json:"arch"`
	XrayVersion   string     `json:"xray_version"`
	CPUPercent    *float64   `json:"cpu_percent"`
	RAMPercent    *float64   `json:"ram_percent"`
	RAMTotal      *int64     `json:"ram_total"`
	UptimeSeconds *int64     `json:"uptime_seconds"`
	Conns         *int64     `json:"conns"`
	ConfigApplied bool       `json:"config_applied"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// Inbound is a managed Xray inbound.
type Inbound struct {
	ID            int64     `json:"id"`
	NodeID        int64     `json:"node_id"`
	Name          string    `json:"name"`
	Tag           string    `json:"tag"`
	Protocol      string    `json:"protocol"` // vless | vmess | trojan
	Listen        string    `json:"listen"`
	Port          int       `json:"port"`
	Network       string    `json:"network"`  // tcp | ws | grpc | http | kcp | httpupgrade
	Security      string    `json:"security"` // none | tls | reality
	SNI           string    `json:"sni"`
	HostHeader    string    `json:"host_header"`
	Path          string    `json:"path"`
	ServiceName   string    `json:"service_name"`
	Flow          string    `json:"flow"`
	CertFile      string    `json:"cert_file"`
	KeyFile       string    `json:"key_file"`
	RealityDest   string    `json:"reality_dest"`
	RealityPriv   string    `json:"reality_private"`
	RealityShort  string    `json:"reality_short"`
	Sniffing      bool      `json:"sniffing"`
	Enabled       bool      `json:"enabled"`
	SettingsJSON  string    `json:"settings_json"`
	StreamJSON    string    `json:"stream_json"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Client is a user account inside an inbound.
type Client struct {
	ID           int64      `json:"id"`
	InboundID    int64      `json:"inbound_id"`
	Name         string     `json:"name"`
	Email        string     `json:"email"`
	UUID         string     `json:"uuid"`
	Flow         string     `json:"flow"`
	TrafficLimit int64      `json:"traffic_limit"` // bytes, 0 = unlimited
	UsedUp       int64      `json:"used_up"`
	UsedDown     int64      `json:"used_down"`
	ExpiresAt    *time.Time `json:"expires_at"`
	Enabled      bool       `json:"enabled"`
	Notes        string     `json:"notes"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	LastActivity *time.Time `json:"last_activity"`
}

// Subscription links a client to its secret subscription token.
type Subscription struct {
	ID        int64      `json:"id"`
	ClientID  int64      `json:"client_id"`
	Token     string     `json:"token"`
	CreatedAt time.Time  `json:"created_at"`
	RotatedAt *time.Time `json:"rotated_at"`
	Revoked   bool       `json:"revoked"`
}

// Outbound is a managed Xray outbound definition.
type Outbound struct {
	ID           int64     `json:"id"`
	NodeID       int64     `json:"node_id"`
	Tag          string    `json:"tag"`
	Protocol     string    `json:"protocol"`
	SettingsJSON string    `json:"settings_json"`
	StreamJSON   string    `json:"stream_json"`
	Enabled      bool      `json:"enabled"`
	Sort         int       `json:"sort"`
	CreatedAt    time.Time `json:"created_at"`
}

// RoutingRule is a Xray routing rule.
type RoutingRule struct {
	ID           int64  `json:"id"`
	NodeID       int64  `json:"node_id"`
	Priority     int    `json:"priority"`
	OutboundTag  string `json:"outbound_tag"`
	DomainsJSON  string `json:"domains_json"`
	IPsJSON      string `json:"ips_json"`
	ProtocolJSON string `json:"protocol_json"`
	InboundTag   string `json:"inbound_tag"`
	Port         string `json:"port"`
	Network      string `json:"network"`
	Enabled      bool   `json:"enabled"`
}

// Backup describes one stored backup archive.
type Backup struct {
	ID            int64      `json:"id"`
	Filename      string     `json:"filename"`
	SizeBytes     int64      `json:"size_bytes"`
	Note          string     `json:"note"`
	SchemaVersion string     `json:"schema_version"`
	CreatedAt     time.Time  `json:"created_at"`
}

// AuditLog is one structured audit entry.
type AuditLog struct {
	ID       int64      `json:"id"`
	TS       time.Time  `json:"ts"`
	AdminID  *int64     `json:"admin_id"`
	Username string     `json:"username"`
	Action   string     `json:"action"`
	Target   string     `json:"target"`
	Detail   string     `json:"detail"`
	IP       string     `json:"ip"`
}

// TrafficDaily is the per-client daily traffic aggregate.
type TrafficDaily struct {
	ClientID int64  `json:"client_id"`
	Day      string `json:"day"`
	Up       int64  `json:"up"`
	Down     int64  `json:"down"`
}

// ClientStatus derives the display state of a client.
func (c *Client) Status() string {
	if !c.Enabled {
		return "disabled"
	}
	if c.ExpiresAt != nil && c.ExpiresAt.Before(time.Now()) {
		return "expired"
	}
	if c.TrafficLimit > 0 && c.UsedUp+c.UsedDown >= c.TrafficLimit {
		return "quota"
	}
	if c.ExpiresAt != nil && time.Until(*c.ExpiresAt) < 7*24*time.Hour {
		return "expiring"
	}
	return "active"
}
