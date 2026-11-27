// Package config loads panel configuration from environment variables.
package config

import (
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// Config holds all runtime configuration of the panel. Everything is
// overridable through environment variables (AP_* prefix).
type Config struct {
	Addr          string // HTTP listen address, AP_ADDR
	DataDir       string // state directory, AP_DATA_DIR
	DBDriver      string // "sqlite" (default) or "postgres", AP_DB_DRIVER
	DBDSN         string // driver specific DSN, AP_DB_DSN
	SessionTTL    time.Duration
	CookieSecure  bool   // set Secure flag on cookies (enable behind TLS reverse proxy)
	WebDir        string // directory with built frontend (web/dist), AP_WEB_DIR
	XrayBinary    string // path to xray binary, AP_XRAY_BINARY
	XrayConfigDir string // directory of the managed Xray configuration
	XrayConfig    string // managed config.json path
	XrayManage    string // child | external | none, AP_XRAY_MANAGE
	XrayRestart   string // restart command for external mode, AP_XRAY_RESTART_CMD
	XrayAPIPort   int    // local Xray stats API port (dokodemo-door), AP_XRAY_API_PORT
}

func envStr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func envBool(key string, def bool) bool {
	switch envStr(key, "") {
	case "1", "true", "TRUE", "yes":
		return true
	case "0", "false", "FALSE", "no":
		return false
	}
	return def
}

// Load builds the configuration from the environment with safe defaults.
func Load() *Config {
	dataDir := envStr("AP_DATA_DIR", "./data")
	cfg := &Config{
		Addr:          envStr("AP_ADDR", ":8080"),
		DataDir:       dataDir,
		DBDriver:      envStr("AP_DB_DRIVER", "sqlite"),
		SessionTTL:    time.Duration(envInt("AP_SESSION_TTL_HOURS", 24)) * time.Hour,
		CookieSecure:  envBool("AP_COOKIE_SECURE", false),
		WebDir:        envStr("AP_WEB_DIR", "./web"),
		XrayBinary:    envStr("AP_XRAY_BINARY", "/usr/local/bin/xray"),
		XrayManage:    envStr("AP_XRAY_MANAGE", "child"),
		XrayRestart:   envStr("AP_XRAY_RESTART_CMD", "systemctl restart xray"),
		XrayAPIPort:   envInt("AP_XRAY_API_PORT", 15490),
	}
	cfg.XrayConfigDir = envStr("AP_XRAY_CONFIG_DIR", filepath.Join(dataDir, "xray"))
	cfg.XrayConfig = envStr("AP_XRAY_CONFIG_PATH", filepath.Join(cfg.XrayConfigDir, "config.json"))
	if cfg.DBDriver == "sqlite" && envStr("AP_DB_DSN", "") == "" {
		cfg.DBDSN = filepath.Join(dataDir, "amir-panel.db")
	} else {
		cfg.DBDSN = envStr("AP_DB_DSN", "")
	}
	return cfg
}
