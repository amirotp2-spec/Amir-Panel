// Package traffic implements the background worker that collects Xray
// statistics, aggregates traffic and enforces quota/expiration policies.
package traffic

import (
	"context"
	"log/slog"
	"strconv"
	"time"

	"amirpanel/internal/audit"
	"amirpanel/internal/models"
	"amirpanel/internal/store"
	"amirpanel/internal/xray"
)

// Collector periodically polls Xray stats APIs and enforces policies.
type Collector struct {
	Store    *store.Store
	Manager  *xray.Manager
	Interval time.Duration
	APIPort  int
	// OnConfigChange is called (nodeID) when enforcement changed clients and
	// the running configuration must be regenerated/reloaded.
	OnConfigChange func(ctx context.Context, nodeID int64) error

	logger *slog.Logger
}

// New builds a Collector.
func New(st *store.Store, m *xray.Manager, interval time.Duration, apiPort int, logger *slog.Logger) *Collector {
	if interval < 5*time.Second {
		interval = 5 * time.Second
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &Collector{Store: st, Manager: m, Interval: interval, APIPort: apiPort, logger: logger}
}

// Run starts the loop; it returns when ctx is cancelled.
func (c *Collector) Run(ctx context.Context) {
	ticker := time.NewTicker(c.Interval)
	defer ticker.Stop()
	// first pass quickly
	c.Tick(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.Tick(ctx)
		}
	}
}

// Tick performs one collection pass over all enabled nodes.
func (c *Collector) Tick(ctx context.Context) {
	nodes, err := c.Store.EnabledNodes(ctx)
	if err != nil {
		c.logger.Error("collector: list nodes", "err", err)
		return
	}
	for i := range nodes {
		node := &nodes[i]
		if ctx.Err() != nil {
			return
		}
		c.pollNode(ctx, node)
	}
	c.enforceExpiry(ctx)
	c.enforceQuota(ctx)
}

func (c *Collector) pollNode(ctx context.Context, node *models.Node) {
	if node == nil {
		return
	}
	addr := node.Address
	port := node.APIPort
	if port <= 0 {
		port = c.APIPort
	}
	client := xray.NewStatsClient(hostPort(addr, port), node.APISecure)
	stats, err := client.QueryStats(ctx, true)
	if err != nil {
		_ = c.Store.SetNodeHealth(ctx, node.ID, "offline", 0, node.XrayVersion)
		return
	}
	latency, _ := client.Probe(ctx)
	_ = c.Store.SetNodeHealth(ctx, node.ID, "online", latency, node.XrayVersion)

	perUser := xray.ParseUserStats(stats)
	for email, delta := range perUser {
		clientRow, err := c.Store.GetClientByEmail(ctx, email)
		if err != nil {
			continue // unknown user (maybe removed)
		}
		if err := c.Store.AddTrafficDelta(ctx, clientRow.ID, delta[0], delta[1]); err != nil {
			c.logger.Error("collector: add traffic", "email", email, "err", err)
		}
	}

	// local node: real system metrics
	if node.IsLocal {
		si := xray.ReadSystemInfo()
		var conns *int64
		if running, pid, _, _ := c.Manager.Status(); running {
			if n, ok := xray.CountProcessConns(pid); ok {
				conns = &n
			}
		}
		if err := c.Store.SetNodeRuntime(ctx, node.ID, si.OSInfo, si.Arch, si.CPUPercent, si.RAMPercent, si.RAMTotal, si.UptimeSec, conns); err != nil {
			c.logger.Error("collector: runtime info", "err", err)
		}
	}
}

// enforceExpiry disables expired clients according to the expire policy.
func (c *Collector) enforceExpiry(ctx context.Context) {
	expired, err := c.Store.ExpiredEnabledClients(ctx)
	if err != nil {
		return
	}
	if len(expired) == 0 {
		return
	}
	settings, _ := c.Store.AllSettings(ctx)
	if settings["expire_policy"] != "disable_client" {
		return // policy: leave enabled, only visible in UI
	}
	for _, cl := range expired {
		if err := c.Store.SetClientEnabled(ctx, cl.ID, false); err == nil {
			audit.Log(c.Store.DB, 0, "system", audit.ActionClientUpdate,
				"client/"+itoa(cl.ID), "auto-disabled: subscription expired", "")
			c.touchNode(ctx, cl.InboundID)
		}
	}
}

// enforceQuota disables clients that reached their traffic limit.
func (c *Collector) enforceQuota(ctx context.Context) {
	over, err := c.Store.OverQuotaClients(ctx)
	if err != nil {
		return
	}
	if len(over) == 0 {
		return
	}
	settings, _ := c.Store.AllSettings(ctx)
	if settings["quota_policy"] != "disable_client" {
		return
	}
	for _, cl := range over {
		if err := c.Store.SetClientEnabled(ctx, cl.ID, false); err == nil {
			audit.Log(c.Store.DB, 0, "system", audit.ActionClientUpdate,
				"client/"+itoa(cl.ID), "auto-disabled: traffic limit reached", "")
			c.touchNode(ctx, cl.InboundID)
		}
	}
}

func (c *Collector) touchNode(ctx context.Context, inboundID int64) {
	in, err := c.Store.GetInbound(ctx, inboundID)
	if err != nil {
		return
	}
	if c.OnConfigChange != nil {
		if err := c.OnConfigChange(ctx, in.NodeID); err != nil {
			c.logger.Error("collector: apply config after enforcement", "node", in.NodeID, "err", err)
		}
	}
}

func hostPort(host string, port int) string {
	if port <= 0 {
		port = 15490
	}
	return host + ":" + strconv.Itoa(port)
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
