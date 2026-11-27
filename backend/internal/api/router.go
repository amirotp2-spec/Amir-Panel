package api

import (
	"log/slog"
	"net/http"
	"time"

	"amirpanel/internal/auth"
	"amirpanel/internal/config"
	"amirpanel/internal/store"
	"amirpanel/internal/xray"
)

// Server carries all dependencies of the API handlers.
type Server struct {
	Store    *store.Store
	Sessions *auth.SessionManager
	Xray     *xray.Manager
	Cfg      *config.Config
	Logger   *slog.Logger
	Started  time.Time
	Version  string
}

// Routes builds the full HTTP handler tree.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	// public endpoints (no session)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("GET /sub/{token}", s.handlePublicSub(false))
	mux.HandleFunc("GET /sub/{token}/raw", s.handlePublicSub(true))

	// auth endpoints: rate limited, no session required
	loginLimiter := auth.NewRateLimiter(1, 5) // burst 5, refill 1/min
	mux.Handle("POST /api/setup", auth.RateLimit(loginLimiter, http.HandlerFunc(s.handleSetup)))
	mux.Handle("POST /api/login", auth.RateLimit(loginLimiter, http.HandlerFunc(s.handleLogin)))
	mux.Handle("GET /api/me", auth.RateLimit(auth.NewRateLimiter(30, 30), http.HandlerFunc(s.handleMe)))

	// authenticated API
	mux.Handle("GET /api/logout-status", s.authed(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		JSON(w, 200, map[string]bool{"ok": true})
	})))
	mux.Handle("POST /api/logout", s.authed(http.HandlerFunc(s.handleLogout)))
	mux.Handle("POST /api/change-password", s.authed(http.HandlerFunc(s.handleChangePassword)))

	s.nodeRoutes(mux)
	s.inboundRoutes(mux)
	s.clientRoutes(mux)
	s.subRoutes(mux)
	s.trafficRoutes(mux)
	s.routingRoutes(mux)
	s.outboundRoutes(mux)
	s.backupRoutes(mux)
	s.miscRoutes(mux)

	return auth.SecurityHeaders(mux)
}

func (s *Server) authed(h http.HandlerFunc) http.Handler {
	return auth.RequireAuth(s.Sessions, auth.RequireCSRF(h))
}

func (s *Server) nodeRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/nodes", s.authed(http.HandlerFunc(s.handleListNodes)))
	mux.Handle("POST /api/nodes", s.authed(http.HandlerFunc(s.handleCreateNode)))
	mux.Handle("GET /api/nodes/{id}", s.authed(http.HandlerFunc(s.handleGetNode)))
	mux.Handle("PUT /api/nodes/{id}", s.authed(http.HandlerFunc(s.handleUpdateNode)))
	mux.Handle("DELETE /api/nodes/{id}", s.authed(http.HandlerFunc(s.handleDeleteNode)))
	mux.Handle("POST /api/nodes/{id}/enable", s.authed(http.HandlerFunc(s.nodeEnable(true))))
	mux.Handle("POST /api/nodes/{id}/disable", s.authed(http.HandlerFunc(s.nodeEnable(false))))
	mux.Handle("POST /api/nodes/{id}/test", s.authed(http.HandlerFunc(s.nodeTest)))
	mux.Handle("POST /api/nodes/{id}/refresh", s.authed(http.HandlerFunc(s.nodeRefresh)))
	mux.Handle("POST /api/nodes/{id}/apply", s.authed(http.HandlerFunc(s.nodeApply)))
	mux.Handle("GET /api/nodes/{id}/config.json", s.authed(http.HandlerFunc(s.nodeConfigDownload)))
}

func (s *Server) inboundRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/inbounds", s.authed(http.HandlerFunc(s.handleListInbounds)))
	mux.Handle("POST /api/inbounds", s.authed(http.HandlerFunc(s.handleCreateInbound)))
	mux.Handle("GET /api/inbounds/{id}", s.authed(http.HandlerFunc(s.handleGetInbound)))
	mux.Handle("PUT /api/inbounds/{id}", s.authed(http.HandlerFunc(s.handleUpdateInbound)))
	mux.Handle("DELETE /api/inbounds/{id}", s.authed(http.HandlerFunc(s.handleDeleteInbound)))
	mux.Handle("POST /api/inbounds/{id}/duplicate", s.authed(http.HandlerFunc(s.inboundDuplicate)))
	mux.Handle("POST /api/inbounds/{id}/enable", s.authed(http.HandlerFunc(s.inboundSetEnabled(true))))
	mux.Handle("POST /api/inbounds/{id}/disable", s.authed(http.HandlerFunc(s.inboundSetEnabled(false))))
	mux.Handle("POST /api/inbounds/{id}/validate", s.authed(http.HandlerFunc(s.inboundValidate)))
	mux.Handle("POST /api/inbounds/{id}/apply", s.authed(http.HandlerFunc(s.inboundApply)))
	mux.Handle("POST /api/inbounds/{id}/reality-keypair", s.authed(http.HandlerFunc(s.inboundRealityKeypair)))
}

func (s *Server) clientRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/clients", s.authed(http.HandlerFunc(s.handleListClients)))
	mux.Handle("POST /api/clients", s.authed(http.HandlerFunc(s.handleCreateClient)))
	mux.Handle("GET /api/clients/{id}", s.authed(http.HandlerFunc(s.handleGetClient)))
	mux.Handle("PUT /api/clients/{id}", s.authed(http.HandlerFunc(s.handleUpdateClient)))
	mux.Handle("DELETE /api/clients/{id}", s.authed(http.HandlerFunc(s.handleDeleteClient)))
	mux.Handle("POST /api/clients/{id}/enable", s.authed(http.HandlerFunc(s.clientSetEnabled(true))))
	mux.Handle("POST /api/clients/{id}/disable", s.authed(http.HandlerFunc(s.clientSetEnabled(false))))
	mux.Handle("POST /api/clients/{id}/reset-traffic", s.authed(http.HandlerFunc(s.clientResetTraffic)))
	mux.Handle("POST /api/clients/{id}/extend", s.authed(http.HandlerFunc(s.clientExtend)))
	mux.Handle("POST /api/clients/{id}/regenerate-sub", s.authed(http.HandlerFunc(s.clientRegenerateSub)))
	mux.Handle("GET /api/clients/{id}/config", s.authed(http.HandlerFunc(s.clientConfig)))
	mux.Handle("GET /api/clients/{id}/subscription", s.authed(http.HandlerFunc(s.clientSubscriptionInfo)))
}

func (s *Server) subRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/subscriptions", s.authed(http.HandlerFunc(s.handleListSubs)))
	mux.Handle("POST /api/subscriptions/{id}/rotate", s.authed(http.HandlerFunc(s.subRotate)))
	mux.Handle("POST /api/subscriptions/{id}/revoke", s.authed(http.HandlerFunc(s.subRevoke)))
}

func (s *Server) trafficRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/dashboard", s.authed(http.HandlerFunc(s.handleDashboard)))
	mux.Handle("GET /api/traffic", s.authed(http.HandlerFunc(s.handleTraffic)))
}

func (s *Server) routingRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/routing", s.authed(http.HandlerFunc(s.handleListRules)))
	mux.Handle("POST /api/routing", s.authed(http.HandlerFunc(s.handleCreateRule)))
	mux.Handle("PUT /api/routing/{id}", s.authed(http.HandlerFunc(s.handleUpdateRule)))
	mux.Handle("DELETE /api/routing/{id}", s.authed(http.HandlerFunc(s.handleDeleteRule)))
	mux.Handle("POST /api/routing/{id}/enable", s.authed(http.HandlerFunc(s.ruleSetEnabled(true))))
	mux.Handle("POST /api/routing/{id}/disable", s.authed(http.HandlerFunc(s.ruleSetEnabled(false))))
	mux.Handle("POST /api/routing/validate", s.authed(http.HandlerFunc(s.ruleValidate)))
}

func (s *Server) outboundRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/outbounds", s.authed(http.HandlerFunc(s.handleListOutbounds)))
	mux.Handle("POST /api/outbounds", s.authed(http.HandlerFunc(s.handleCreateOutbound)))
	mux.Handle("PUT /api/outbounds/{id}", s.authed(http.HandlerFunc(s.handleUpdateOutbound)))
	mux.Handle("DELETE /api/outbounds/{id}", s.authed(http.HandlerFunc(s.handleDeleteOutbound)))
	mux.Handle("POST /api/outbounds/{id}/enable", s.authed(http.HandlerFunc(s.outboundSetEnabled(true))))
	mux.Handle("POST /api/outbounds/{id}/disable", s.authed(http.HandlerFunc(s.outboundSetEnabled(false))))
	mux.Handle("POST /api/outbounds/validate", s.authed(http.HandlerFunc(s.outboundValidate)))
}

func (s *Server) backupRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/backups", s.authed(http.HandlerFunc(s.handleListBackups)))
	mux.Handle("POST /api/backups", s.authed(http.HandlerFunc(s.handleCreateBackup)))
	mux.Handle("GET /api/backups/{id}/download", s.authed(http.HandlerFunc(s.handleDownloadBackup)))
	mux.Handle("POST /api/backups/{id}/restore", s.authed(http.HandlerFunc(s.handleRestoreBackup)))
	mux.Handle("DELETE /api/backups/{id}", s.authed(http.HandlerFunc(s.handleDeleteBackup)))
}

func (s *Server) miscRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/logs", s.authed(http.HandlerFunc(s.handleLogs)))
	mux.Handle("GET /api/logs/xray", s.authed(http.HandlerFunc(s.handleXrayLog)))
	mux.Handle("GET /api/settings", s.authed(http.HandlerFunc(s.handleGetSettings)))
	mux.Handle("PUT /api/settings", s.authed(http.HandlerFunc(s.handleSaveSettings)))
	mux.Handle("GET /api/system", s.authed(http.HandlerFunc(s.handleSystem)))
	mux.Handle("GET /api/xray/status", s.authed(http.HandlerFunc(s.handleXrayStatus)))
	mux.Handle("POST /api/xray/restart", s.authed(http.HandlerFunc(s.handleXrayRestart)))
}

