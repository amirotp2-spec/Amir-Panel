package api

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"amirpanel/internal/audit"
	"amirpanel/internal/auth"
	"amirpanel/internal/models"
	"amirpanel/internal/store"
	"amirpanel/internal/xray"
)

func authAdminID(r *http.Request) int64 { return auth.AdminID(r.Context()) }

func storeClientFilter(inboundID int64) store.ClientFilter {
	return store.ClientFilter{InboundID: inboundID}
}

// --- nodes ---------------------------------------------------------------

func (s *Server) handleListNodes(w http.ResponseWriter, r *http.Request) {
	nodes, err := s.Store.ListNodes(r.Context())
	if err != nil {
		Err(w, 500, "failed to list nodes")
		return
	}
	if nodes == nil {
		nodes = []models.Node{}
	}
	JSON(w, 200, nodes)
}

func (s *Server) handleGetNode(w http.ResponseWriter, r *http.Request) {
	n, err := s.Store.GetNode(r.Context(), PathID(r))
	if err != nil {
		Err(w, 404, "node not found")
		return
	}
	JSON(w, 200, n)
}

func (s *Server) handleCreateNode(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name       string `json:"name"`
		Address    string `json:"address"`
		PublicAddr string `json:"public_addr"`
		APIPort    int    `json:"api_port"`
		APISecure  bool   `json:"api_secure"`
		Enabled    *bool  `json:"enabled"`
	}
	if err := Decode(r, &req); err != nil {
		Err(w, 400, err.Error())
		return
	}
	n := models.Node{
		Name:       strings.TrimSpace(req.Name),
		Address:    strings.TrimSpace(req.Address),
		PublicAddr: strings.TrimSpace(req.PublicAddr),
		APIPort:    req.APIPort,
		APISecure:  req.APISecure,
		Enabled:    true, // default: enabled unless explicitly disabled
	}
	if req.Enabled != nil {
		n.Enabled = *req.Enabled
	}
	if n.Name == "" || n.Address == "" {
		Err(w, 400, "name and address are required")
		return
	}
	if net.ParseIP(n.Address) == nil && !strings.Contains(n.Address, ".") {
		Err(w, 400, "address must be an IP or hostname")
		return
	}
	if n.APIPort < 0 || n.APIPort > 65535 {
		Err(w, 400, "api_port must be 0-65535")
		return
	}
	n.IsLocal = false
	id, err := s.Store.CreateNode(r.Context(), &n)
	if err != nil {
		Err(w, 500, "failed to create node")
		return
	}
	audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionNodeCreate,
		"node/"+itoa(id), "created node "+n.Name, auth.ClientIP(r))
	created, _ := s.Store.GetNode(r.Context(), id)
	JSON(w, 201, created)
}

func (s *Server) handleUpdateNode(w http.ResponseWriter, r *http.Request) {
	id := PathID(r)
	existing, err := s.Store.GetNode(r.Context(), id)
	if err != nil {
		Err(w, 404, "node not found")
		return
	}
	var n models.Node
	if err := Decode(r, &n); err != nil {
		Err(w, 400, err.Error())
		return
	}
	n.Name = strings.TrimSpace(n.Name)
	n.Address = strings.TrimSpace(n.Address)
	if n.Name == "" || n.Address == "" {
		Err(w, 400, "name and address are required")
		return
	}
	existing.Name = n.Name
	existing.Address = n.Address
	existing.PublicAddr = strings.TrimSpace(n.PublicAddr)
	existing.APIPort = n.APIPort
	existing.APISecure = n.APISecure
	existing.Enabled = n.Enabled
	if err := s.Store.UpdateNode(r.Context(), existing); err != nil {
		Err(w, 500, "failed to update node")
		return
	}
	audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionNodeUpdate,
		"node/"+itoa(id), "updated node "+n.Name, auth.ClientIP(r))
	JSON(w, 200, existing)
}

func (s *Server) handleDeleteNode(w http.ResponseWriter, r *http.Request) {
	id := PathID(r)
	n, err := s.Store.GetNode(r.Context(), id)
	if err != nil {
		Err(w, 404, "node not found")
		return
	}
	if err := s.Store.DeleteNode(r.Context(), id); err != nil {
		Err(w, 500, "failed to delete node")
		return
	}
	audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionNodeDelete,
		"node/"+itoa(id), "deleted node "+n.Name, auth.ClientIP(r))
	JSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) nodeEnable(enabled bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := PathID(r)
		if err := s.Store.SetNodeEnabled(r.Context(), id, enabled); err != nil {
			Err(w, 500, "failed to update node")
			return
		}
		verb := "enabled"
		if !enabled {
			verb = "disabled"
		}
		audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionNodeUpdate,
			"node/"+itoa(id), verb, auth.ClientIP(r))
		JSON(w, 200, map[string]bool{"ok": true})
	}
}

// nodeTest performs a TCP connect to the node API address and reports latency.
func (s *Server) nodeTest(w http.ResponseWriter, r *http.Request) {
	n, err := s.Store.GetNode(r.Context(), PathID(r))
	if err != nil {
		Err(w, 404, "node not found")
		return
	}
	port := n.APIPort
	if port <= 0 {
		port = s.Cfg.XrayAPIPort
	}
	start := time.Now()
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(n.Address, fmt.Sprintf("%d", port)), 5*time.Second)
	latency := time.Since(start).Milliseconds()
	if err != nil {
		_ = s.Store.SetNodeHealth(r.Context(), n.ID, "offline", 0, n.XrayVersion)
		JSON(w, 200, map[string]any{"ok": false, "error": "connection failed: " + err.Error(), "latency_ms": latency})
		return
	}
	_ = conn.Close()
	_ = s.Store.SetNodeHealth(r.Context(), n.ID, "online", latency, n.XrayVersion)
	audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionNodeTest,
		"node/"+itoa(n.ID), fmt.Sprintf("connection ok, %d ms", latency), auth.ClientIP(r))
	JSON(w, 200, map[string]any{"ok": true, "latency_ms": latency})
}

// nodeRefresh probes the stats API and refreshes local system info.
func (s *Server) nodeRefresh(w http.ResponseWriter, r *http.Request) {
	n, err := s.Store.GetNode(r.Context(), PathID(r))
	if err != nil {
		Err(w, 404, "node not found")
		return
	}
	port := n.APIPort
	if port <= 0 {
		port = s.Cfg.XrayAPIPort
	}
	if n.IsLocal {
		if running, _, _, _ := s.Xray.Status(); running {
			si := xray.ReadSystemInfo()
			var conns *int64
			if _, pid, _, _ := s.Xray.Status(); pid > 0 {
				if c, ok := xray.CountProcessConns(pid); ok {
					conns = &c
				}
			}
			_ = s.Store.SetNodeRuntime(r.Context(), n.ID, si.OSInfo, si.Arch, si.CPUPercent, si.RAMPercent, si.RAMTotal, si.UptimeSec, conns)
		}
		if v, err := s.Xray.Version(r.Context()); err == nil {
			n.XrayVersion = v
		}
	}
	client := xray.NewStatsClient(net.JoinHostPort(n.Address, fmt.Sprintf("%d", port)), n.APISecure)
	latency, err := client.Probe(r.Context())
	if err != nil {
		_ = s.Store.SetNodeHealth(r.Context(), n.ID, "offline", 0, n.XrayVersion)
		JSON(w, 200, map[string]any{"ok": false, "error": "Xray stats API unreachable: " + err.Error()})
		return
	}
	_ = s.Store.SetNodeHealth(r.Context(), n.ID, "online", latency, n.XrayVersion)
	updated, _ := s.Store.GetNode(r.Context(), n.ID)
	JSON(w, 200, updated)
}

// nodeConfigDownload returns the rendered config.json for a node.
func (s *Server) nodeConfigDownload(w http.ResponseWriter, r *http.Request) {
	n, err := s.Store.GetNode(r.Context(), PathID(r))
	if err != nil {
		Err(w, 404, "node not found")
		return
	}
	buf, problems, err := s.renderNode(r.Context(), n)
	if err != nil {
		Err(w, 500, err.Error())
		return
	}
	if len(problems) > 0 {
		Errf(w, 400, "configuration has problems: %s", strings.Join(problems, "; "))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"amir-panel-node-%d-config.json\"", n.ID))
	_, _ = w.Write(buf)
}

// nodeApply validates and applies the rendered configuration.
func (s *Server) nodeApply(w http.ResponseWriter, r *http.Request) {
	n, err := s.Store.GetNode(r.Context(), PathID(r))
	if err != nil {
		Err(w, 404, "node not found")
		return
	}
	if err := s.ApplyNodeConfig(r.Context(), n, s.adminUsername(r), auth.ClientIP(r)); err != nil {
		Err(w, 500, err.Error())
		return
	}
	JSON(w, 200, map[string]bool{"ok": true})
}

// --- shared apply pipeline ----------------------------------------------

// renderNode renders the full Xray configuration for a node from the database.
func (s *Server) renderNode(ctx context.Context, n *models.Node) ([]byte, []string, error) {
	inbounds, err := s.Store.ListInbounds(ctx, n.ID)
	if err != nil {
		return nil, nil, err
	}
	outbounds, err := s.Store.ListOutbounds(ctx, n.ID)
	if err != nil {
		return nil, nil, err
	}
	rules, err := s.Store.ListRules(ctx, n.ID)
	if err != nil {
		return nil, nil, err
	}
	clientsByInbound := map[int64][]models.Client{}
	for _, in := range inbounds {
		cls, err := s.Store.ListClients(ctx, storeClientFilter(in.ID))
		if err != nil {
			return nil, nil, err
		}
		clientsByInbound[in.ID] = cls
	}
	settings, _ := s.Store.AllSettings(ctx)
	apiPort := n.APIPort
	if n.IsLocal {
		apiPort = s.Cfg.XrayAPIPort
	}
	return xray.Render(n, inbounds, clientsByInbound, outbounds, rules, settings["xray_loglevel"], apiPort)
}

func (s *Server) ApplyNodeConfig(ctx context.Context, n *models.Node, username, ip string) error {
	buf, problems, err := s.renderNode(ctx, n)
	if err != nil {
		return fmt.Errorf("render failed: %w", err)
	}
	if len(problems) > 0 {
		return fmt.Errorf("configuration rejected: %s", strings.Join(problems, "; "))
	}

	if n.IsLocal && s.Cfg.XrayManage != "none" {
		// validate with the real binary (hard failure on rejection)
		ok, msg, err := s.Xray.Validate(ctx, buf)
		if err != nil {
			return fmt.Errorf("configuration NOT applied: %v", err)
		}
		if !ok && msg != "" && !strings.Contains(msg, "not support") {
			return fmt.Errorf("configuration NOT applied: validation failed: %s", msg)
		}
		if err := s.Xray.ApplyConfig(ctx, buf, func(b []byte) (bool, string, error) { return true, "", nil }); err != nil {
			return fmt.Errorf("failed to write configuration: %w", err)
		}
		if err := s.Xray.Restart(ctx); err != nil {
			return fmt.Errorf("configuration written but restart failed: %w", err)
		}
		// verify the stats API answers (retry while Xray boots)
		port := s.Cfg.XrayAPIPort
		client := xray.NewStatsClient(fmt.Sprintf("127.0.0.1:%d", port), false)
		var probeErr error
		for attempt := 0; attempt < 6; attempt++ {
			verifyCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
			_, probeErr = client.Probe(verifyCtx)
			cancel()
			if probeErr == nil {
				break
			}
			time.Sleep(1500 * time.Millisecond)
		}
		_ = s.Store.SetNodeConfigApplied(ctx, n.ID, true)
		audit.Log(s.Store.DB, auth.AdminID(ctx), username, audit.ActionInboundApply,
			"node/"+itoa(n.ID), "configuration applied and Xray restarted", ip)
		if probeErr != nil {
			return fmt.Errorf("configuration applied and Xray restarted, but the stats API is not reachable yet (%v)", probeErr)
		}
		return nil
	}

	// remote node: generate config for download; the panel cannot apply it directly
	genDir := s.Cfg.XrayConfigDir
	_ = genDir
	audit.Log(s.Store.DB, 0, username, audit.ActionInboundApply,
		"node/"+itoa(n.ID), "configuration generated for remote node (download to install)", ip)
	return nil
}
