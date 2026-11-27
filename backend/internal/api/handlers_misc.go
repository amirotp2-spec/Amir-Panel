package api

import (
	"net/http"
	"runtime"
	"time"

	"amirpanel/internal/audit"
	"amirpanel/internal/auth"
	"amirpanel/internal/models"
	"amirpanel/internal/xray"
)

// --- logs ------------------------------------------------------------------

func (s *Server) handleLogs(w http.ResponseWriter, r *http.Request) {
	limit := int(QueryInt64(r, "limit"))
	logs, err := s.Store.Logs(r.Context(), QueryStr(r, "action"), limit)
	if err != nil {
		Err(w, 500, "failed to read audit logs")
		return
	}
	if logs == nil {
		logs = []models.AuditLog{}
	}
	JSON(w, 200, logs)
}

// handleXrayLog returns the tail of the local Xray process log.
func (s *Server) handleXrayLog(w http.ResponseWriter, r *http.Request) {
	lines := s.Xray.TailLog(200)
	if lines == nil {
		lines = []string{}
	}
	JSON(w, 200, map[string]any{
		"lines":     lines,
		"available": len(lines) > 0,
		"hint":      "Xray process logs are available in child-management mode",
	})
}

// --- settings ----------------------------------------------------------------

func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	values, err := s.Store.AllSettings(r.Context())
	if err != nil {
		Err(w, 500, "failed to read settings")
		return
	}
	JSON(w, 200, values)
}

func (s *Server) handleSaveSettings(w http.ResponseWriter, r *http.Request) {
	var req map[string]string
	if err := Decode(r, &req); err != nil {
		Err(w, 400, err.Error())
		return
	}
	// only known settings are writable
	allowed := map[string]bool{
		"language": true, "theme": true, "session_ttl_hours": true, "quota_policy": true,
		"expire_policy": true, "traffic_interval_seconds": true, "subscription_base_url": true,
		"backup_retention": true, "xray_loglevel": true, "public_site_url": true,
	}
	filtered := map[string]string{}
	for k, v := range req {
		if allowed[k] {
			filtered[k] = v
		}
	}
	if len(filtered) == 0 {
		Err(w, 400, "no valid settings provided")
		return
	}
	if filtered["quota_policy"] != "" && filtered["quota_policy"] != "disable_client" && filtered["quota_policy"] != "notify_only" {
		Err(w, 400, "quota_policy must be disable_client or notify_only")
		return
	}
	if filtered["expire_policy"] != "" && filtered["expire_policy"] != "disable_client" && filtered["expire_policy"] != "notify_only" {
		Err(w, 400, "expire_policy must be disable_client or notify_only")
		return
	}
	if err := s.Store.SaveSettings(r.Context(), filtered); err != nil {
		Err(w, 500, "failed to save settings")
		return
	}
	audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionSettingsSave,
		"settings", "updated settings", auth.ClientIP(r))
	JSON(w, 200, map[string]bool{"ok": true})
}

// --- system ----------------------------------------------------------------

func (s *Server) handleSystem(w http.ResponseWriter, r *http.Request) {
	si := xray.ReadSystemInfo()
	xrayVersion := "unavailable"
	if v, err := s.Xray.Version(r.Context()); err == nil {
		xrayVersion = v
	}
	running, pid, uptime, lastErr := s.Xray.Status()
	JSON(w, 200, map[string]any{
		"app_version":  s.Version,
		"go_version":   runtime.Version(),
		"os":           si.OSInfo,
		"arch":         si.Arch,
		"db_driver":    s.Store.DB.Driver,
		"panel_uptime": int64(time.Since(s.Started).Seconds()),
		"server_time":  time.Now().UTC(),
		"xray": map[string]any{
			"binary":       s.Xray.DetectBinary(),
			"version":      xrayVersion,
			"manage_mode":  s.Cfg.XrayManage,
			"config_path":  s.Cfg.XrayConfig,
			"api_port":     s.Cfg.XrayAPIPort,
			"running":      running,
			"pid":          pid,
			"uptime":       uptime,
			"last_error":   lastErr,
		},
	})
}

// handleXrayStatus returns the current local Xray state.
func (s *Server) handleXrayStatus(w http.ResponseWriter, r *http.Request) {
	running, pid, uptime, lastErr := s.Xray.Status()
	JSON(w, 200, map[string]any{
		"running": running, "pid": pid, "uptime": uptime, "last_error": lastErr,
		"manage_mode": s.Cfg.XrayManage,
		"config_path": s.Cfg.XrayConfig,
	})
}

// handleXrayRestart restarts the local Xray service.
func (s *Server) handleXrayRestart(w http.ResponseWriter, r *http.Request) {
	if err := s.Xray.Restart(r.Context()); err != nil {
		Err(w, 500, "restart failed: "+err.Error())
		return
	}
	audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionXrayRestart,
		"xray", "manual restart", auth.ClientIP(r))
	JSON(w, 200, map[string]bool{"ok": true})
}
