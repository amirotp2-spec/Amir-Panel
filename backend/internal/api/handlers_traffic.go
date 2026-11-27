package api

import (
	"net/http"
	"time"

	"amirpanel/internal/audit"
	"amirpanel/internal/auth"
	"amirpanel/internal/models"
	"amirpanel/internal/store"
)

func auditLogRotate(s *Server, r *http.Request, clientID int64) {
	audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionSubRotate,
		"client/"+itoa(clientID), "subscription token rotated", auth.ClientIP(r))
}

func auditLogRevoke(s *Server, r *http.Request) {
	audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionSubRevoke,
		"subscription/"+itoa(PathID(r)), "subscription token revoked", auth.ClientIP(r))
}

// handleDashboard returns the aggregated dashboard statistics.
func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	nodeID := QueryInt64(r, "node_id")
	dash := store.Dashboard{}

	total, online, offline, err := s.Store.NodeCounts(r.Context(), nodeID)
	if err != nil {
		Err(w, 500, "database error")
		return
	}
	dash.NodesTotal, dash.NodesOnline, dash.NodesOffline = total, online, offline

	clientsTotal, active, expired, disabled, quota, err := s.Store.ClientCounts(r.Context(), nodeID)
	if err != nil {
		Err(w, 500, "database error")
		return
	}
	dash.ClientsTotal = clientsTotal
	dash.ClientsActive = active
	dash.ClientsExpired = expired
	dash.ClientsDisabled = disabled
	dash.ClientsQuota = quota

	up, down, err := s.Store.Totals(r.Context(), nodeID)
	if err != nil {
		Err(w, 500, "database error")
		return
	}
	dash.TotalUp, dash.TotalDown = up, down

	today := time.Now().UTC().Format("2006-01-02")
	dUp, dDown, _ := s.Store.DayTotals(r.Context(), today, nodeID)
	dash.TodayUp, dash.TodayDown = dUp, dDown

	// live connection count comes from the local node metrics (real /proc data)
	if nodes, err := s.Store.ListNodes(r.Context()); err == nil {
		for _, n := range nodes {
			if n.IsLocal && n.Conns != nil {
				dash.Conns = *n.Conns
				dash.ConnsKnown = true
			}
			if n.IsLocal {
				dash.CPU = n.CPUPercent
				dash.RAM = n.RAMPercent
			}
		}
	}

	if logs, err := s.Store.Logs(r.Context(), "", 10); err == nil {
		if logs == nil {
			logs = []models.AuditLog{}
		}
		dash.RecentActivity = logs
	}
	if nodes, err := s.Store.ListNodes(r.Context()); err == nil {
		if nodes == nil {
			nodes = []models.Node{}
		}
		dash.NodeHealth = nodes
	}
	if exp, err := s.Store.ExpiringSoon(r.Context(), nodeID, 7); err == nil {
		if exp == nil {
			exp = []models.Client{}
		}
		dash.ExpiringSoon = exp
	}
	if series, err := s.Store.TrafficSeries(r.Context(), "daily", "", nodeID); err == nil {
		if series == nil {
			series = []store.TrafficPoint{}
		}
		dash.Series = series
	}
	JSON(w, 200, dash)
}

// handleTraffic returns traffic statistics for the Traffic page.
func (s *Server) handleTraffic(w http.ResponseWriter, r *http.Request) {
	nodeID := QueryInt64(r, "node_id")
	rng := QueryStr(r, "range")
	if rng == "" {
		rng = "daily"
	}
	if rng != "daily" && rng != "weekly" && rng != "monthly" && rng != "total" {
		Err(w, 400, "range must be daily, weekly, monthly or total")
		return
	}
	series, err := s.Store.TrafficSeries(r.Context(), rng, "", nodeID)
	if err != nil {
		Err(w, 500, "failed to aggregate traffic")
		return
	}
	if series == nil {
		series = []store.TrafficPoint{}
	}
	up, down, _ := s.Store.Totals(r.Context(), nodeID)
	today := time.Now().UTC().Format("2006-01-02")
	dUp, dDown, _ := s.Store.DayTotals(r.Context(), today, nodeID)
	monthAgo := time.Now().UTC().AddDate(0, -1, 0).Format("2006-01-02")
	top, _ := s.Store.TopClients(r.Context(), monthAgo, nodeID, 10)
	if top == nil {
		top = []map[string]any{}
	}
	inbounds, _ := s.Store.InboundTotals(r.Context(), nodeID)
	if inbounds == nil {
		inbounds = []map[string]any{}
	}
	JSON(w, 200, map[string]any{
		"range":          rng,
		"series":         series,
		"total_up":       up,
		"total_down":     down,
		"today_up":       dUp,
		"today_down":     dDown,
		"top_clients":    top,
		"input_totals":   inbounds,
	})
}
