// Package app wires all components together and runs the HTTP server.
package app

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"amirpanel/internal/api"
	"amirpanel/internal/auth"
	"amirpanel/internal/config"
	"amirpanel/internal/database"
	"amirpanel/internal/models"
	"amirpanel/internal/store"
	"amirpanel/internal/traffic"
	"amirpanel/internal/xray"
)

// Version is the application version (overridable via -ldflags).
var Version = "1.0.0"

// Run boots the panel and blocks until shutdown.
func Run(cfg *config.Config, logger *slog.Logger) error {
	// data directories
	for _, dir := range []string{cfg.DataDir, cfg.XrayConfigDir, cfg.XrayBackupsDir(), cfg.BackupsDir(), cfg.LogsDir()} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}

	db, err := database.Open(cfg.DBDriver, cfg.DBDSN)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := database.Migrate(db); err != nil {
		return err
	}
	st := store.New(db)

	// local node is auto-registered when the panel manages a local Xray
	if cfg.XrayManage != "none" {
		if _, err := st.LocalNode(context.Background()); err != nil {
			_, cerr := st.CreateNode(context.Background(), &models.Node{
				Name: "Local server", Address: "127.0.0.1",
				APIPort: cfg.XrayAPIPort, Enabled: true, IsLocal: true,
			})
			if cerr != nil {
				logger.Warn("could not register local node", "err", cerr)
			} else {
				logger.Info("registered local Xray node")
			}
		}
	}

	sessions := auth.NewSessionManager(db, cfg.SessionTTL)
	xm := xray.NewManager(cfg)

	srv := &api.Server{
		Store:    st,
		Sessions: sessions,
		Xray:     xm,
		Cfg:      cfg,
		Logger:   logger,
		Started:  time.Now(),
		Version:  Version,
	}
	handler := srv.Routes()
	handler = withStatic(handler, cfg.WebDir, logger)

	interval := 30 * time.Second
	if sec, ok := settingInt(st, "traffic_interval_seconds"); ok {
		interval = time.Duration(sec) * time.Second
	}
	collector := traffic.New(st, xm, interval, cfg.XrayAPIPort, logger)
	collector.OnConfigChange = func(ctx context.Context, nodeID int64) error {
		// regenerate + reload the running config after enforcement changes
		node, err := st.GetNode(ctx, nodeID)
		if err != nil || !node.IsLocal || cfg.XrayManage == "none" {
			return nil
		}
		return srv.ApplyNodeConfig(ctx, node, "system", "")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		if cfg.XrayManage == "child" {
			// start Xray only after a config exists (created by the first Apply)
			waitForConfig(cfg.XrayConfig, 60*time.Second)
			if err := xm.Start(ctx); err != nil {
				logger.Warn("xray child start failed", "err", err)
			} else {
				logger.Info("xray child process started")
			}
		}
	}()
	go collector.Run(ctx)
	go func() {
		for {
			time.Sleep(time.Hour)
			if err := sessions.Purge(context.Background()); err != nil {
				logger.Warn("session purge failed", "err", err)
			}
		}
	}()

	httpSrv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      120 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("Amir Panel listening", "addr", cfg.Addr, "version", Version, "db", cfg.DBDriver)
		errCh <- httpSrv.ListenAndServe()
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	select {
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			xm.Stop()
			cancel()
			return err
		}
	case sig := <-stop:
		logger.Info("shutdown signal", "signal", sig.String())
	}

	shCtx, shCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shCancel()
	_ = httpSrv.Shutdown(shCtx)
	cancel()
	xm.Stop()
	logger.Info("Amir Panel stopped")
	return nil
}

func waitForConfig(path string, timeout time.Duration) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			time.Sleep(500 * time.Millisecond) // let the write settle
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func settingInt(st *store.Store, key string) (int, bool) {
	settings, err := st.AllSettings(context.Background())
	if err != nil {
		return 0, false
	}
	v, ok := settings[key]
	if !ok {
		return 0, false
	}
	var n int
	for _, c := range v {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, true
}

// withStatic serves the built frontend as a SPA (index.html fallback).
func withStatic(next http.Handler, webDir string, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if strings.HasPrefix(p, "/api/") || strings.HasPrefix(p, "/sub/") || p == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		if fi, err := os.Stat(filepath.Join(webDir, filepath.Clean("/"+p))); err == nil && !fi.IsDir() {
			http.ServeFile(w, r, filepath.Join(webDir, filepath.Clean("/"+p)))
			return
		}
		index := filepath.Join(webDir, "index.html")
		if _, err := os.Stat(index); err != nil {
			http.Error(w, "frontend not built; set AP_WEB_DIR to the built web directory", http.StatusNotFound)
			return
		}
		http.ServeFile(w, r, index)
	})
}
