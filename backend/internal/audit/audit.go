// Package audit writes structured audit log entries.
package audit

import (
	"context"

	"amirpanel/internal/database"
)

// Action names used across the panel.
const (
	ActionLoginSuccess  = "auth.login.success"
	ActionLoginFailure  = "auth.login.failure"
	ActionLogout        = "auth.logout"
	ActionSetup         = "auth.setup"
	ActionNodeCreate    = "node.create"
	ActionNodeUpdate    = "node.update"
	ActionNodeDelete    = "node.delete"
	ActionNodeTest      = "node.test"
	ActionInboundCreate = "inbound.create"
	ActionInboundUpdate = "inbound.update"
	ActionInboundDelete = "inbound.delete"
	ActionInboundApply  = "inbound.apply"
	ActionClientCreate  = "client.create"
	ActionClientUpdate  = "client.update"
	ActionClientDelete  = "client.delete"
	ActionSubRotate     = "subscription.rotate"
	ActionSubRevoke     = "subscription.revoke"
	ActionBackupCreate  = "backup.create"
	ActionBackupRestore = "backup.restore"
	ActionBackupDelete  = "backup.delete"
	ActionSettingsSave  = "settings.save"
	ActionXrayRestart   = "xray.restart"
	ActionRoutingSave   = "routing.save"
	ActionRoutingApply  = "routing.apply"
	ActionOutboundSave  = "outbound.save"
)

// Log writes an audit entry. Failures are swallowed (audit must never break
// the request path) but reported via slog by the caller if needed.
func Log(db *database.DB, adminID int64, username, action, target, detail, ip string) {
	_, _ = db.Exec(context.Background(),
		`INSERT INTO audit_logs (admin_id, username, action, target, detail, ip) VALUES (?, ?, ?, ?, ?, ?)`,
		adminID, username, action, target, detail, ip)
}
