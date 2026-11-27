package config

import "path/filepath"

// Accessors used by the xray.Manager interface.

func (c *Config) XrayBinaryPath() string  { return c.XrayBinary }
func (c *Config) XrayConfigPath() string  { return c.XrayConfig }
func (c *Config) XrayManageMode() string  { return c.XrayManage }
func (c *Config) XrayRestartCmd() string  { return c.XrayRestart }
func (c *Config) XrayLogsDir() string     { return filepath.Join(c.DataDir, "logs") }
func (c *Config) XrayBackupsDir() string  { return filepath.Join(c.XrayConfigDir, "backups") }
func (c *Config) BackupsDir() string      { return filepath.Join(c.DataDir, "backups") }
func (c *Config) LogsDir() string         { return filepath.Join(c.DataDir, "logs") }
