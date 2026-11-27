package xray

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Manager controls the local Xray binary. Three modes:
//   child    - the panel starts/supervises the Xray process itself
//   external - Xray is managed by the administrator (systemd/docker);
//              the panel runs a configurable restart command after changes
//   none     - the panel only renders/validates configurations
type Manager struct {
	Cfg        interface {
		XrayBinaryPath() string
		XrayConfigPath() string
		XrayManageMode() string
		XrayRestartCmd() string
		XrayLogsDir() string
		XrayBackupsDir() string
	}

	// baseCtx owns the child process lifetime — never a request context,
	// which is cancelled as soon as the HTTP response is written.
	baseCtx   context.Context
	mu        sync.Mutex
	cmd       *exec.Cmd
	cancel    context.CancelFunc
	startedAt time.Time
	stopping  bool
	lastErr   string
}

// NewManager builds a Manager.
func NewManager(cfg interface {
	XrayBinaryPath() string
	XrayConfigPath() string
	XrayManageMode() string
	XrayRestartCmd() string
	XrayLogsDir() string
	XrayBackupsDir() string
}) *Manager {
	return &Manager{Cfg: cfg, baseCtx: context.Background()}
}

func (m *Manager) mode() string { return m.Cfg.XrayManageMode() }

// Version returns the xray binary version string, or an error when the
// binary is unavailable.
func (m *Manager) Version(ctx context.Context) (string, error) {
	bin := m.Cfg.XrayBinaryPath()
	if _, err := os.Stat(bin); err != nil {
		if lp, lerr := exec.LookPath("xray"); lerr == nil {
			bin = lp
		} else {
			return "", fmt.Errorf("xray binary not found at %s and not in PATH", bin)
		}
	}
	cctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, bin, "version").Output()
	if err != nil {
		return "", fmt.Errorf("xray version: %w", err)
	}
	line := strings.SplitN(string(out), "\n", 2)[0]
	return strings.TrimSpace(line), nil
}

// DetectBinary returns the resolved xray binary path.
func (m *Manager) DetectBinary() string {
	bin := m.Cfg.XrayBinaryPath()
	if _, err := os.Stat(bin); err == nil {
		return bin
	}
	if lp, lerr := exec.LookPath("xray"); lerr == nil {
		return lp
	}
	return bin
}

// Start launches Xray as a supervised child process (mode "child").
func (m *Manager) Start(ctx context.Context) error {
	if m.mode() != "child" {
		return nil
	}
	bin := m.DetectBinary()
	if _, err := os.Stat(bin); err != nil {
		return fmt.Errorf("xray binary not found (%s): %w", bin, err)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cmd != nil && m.cmd.ProcessState == nil {
		return errors.New("xray already running")
	}
	cfgPath := m.Cfg.XrayConfigPath()
	if _, err := os.Stat(cfgPath); err != nil {
		return fmt.Errorf("xray config not found (%s)", cfgPath)
	}
	logsDir := m.Cfg.XrayLogsDir()
	_ = os.MkdirAll(logsDir, 0o755)
	logPath := filepath.Join(logsDir, "xray.log")

	// the child must NOT inherit any request context
	cctx, cancel := context.WithCancel(m.baseCtx)
	cmd := exec.CommandContext(cctx, bin, "run", "-c", cfgPath)
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		cancel()
		return err
	}
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		cancel()
		_ = logFile.Close()
		m.lastErr = err.Error()
		return fmt.Errorf("start xray: %w", err)
	}
	m.cmd = cmd
	m.cancel = cancel
	m.startedAt = time.Now()
	m.lastErr = ""
	go func() {
		werr := cmd.Wait()
		_ = logFile.Close()
		slog.Warn("xray child exited", "err", fmt.Sprint(werr), "stopping", m.stopping, "ctx_done", m.baseCtx.Err() != nil)
		if m.mode() == "child" && !m.stopping && m.baseCtx.Err() == nil {
			// supervisor: restart with backoff
			time.Sleep(2 * time.Second)
			if m.mode() == "child" && !m.stopping && m.baseCtx.Err() == nil {
				if serr := m.Start(m.baseCtx); serr != nil {
					slog.Error("xray supervisor restart failed", "err", serr.Error())
				} else {
					slog.Info("xray supervisor restarted child")
				}
			}
		}
	}()
	return nil
}

// Stop terminates the supervised child process.
func (m *Manager) Stop() {
	m.mu.Lock()
	m.stopping = true
	cmd, cancel := m.cmd, m.cancel
	m.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		done := make(chan struct{})
		go func() { _, _ = cmd.Process.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			_ = cmd.Process.Kill()
		}
	}
	if cancel != nil {
		cancel()
	}
}

// Restart restarts Xray according to the configured mode.
func (m *Manager) Restart(ctx context.Context) error {
	switch m.mode() {
	case "child":
		m.Stop()
		m.mu.Lock()
		m.stopping = false
		m.mu.Unlock()
		// the child must live on the manager's own context, not the request's
		return m.Start(m.baseCtx)
	case "external":
		cmdStr := m.Cfg.XrayRestartCmd()
		if strings.TrimSpace(cmdStr) == "" {
			return errors.New("external mode: no restart command configured (AP_XRAY_RESTART_CMD)")
		}
		cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		out, err := exec.CommandContext(cctx, "sh", "-c", cmdStr).CombinedOutput()
		if err != nil {
			return fmt.Errorf("restart command failed: %v: %s", err, strings.TrimSpace(string(out)))
		}
		return nil
	case "none":
		return errors.New("xray management is disabled (AP_XRAY_MANAGE=none); apply the configuration manually")
	default:
		return fmt.Errorf("unknown xray manage mode %q", m.mode())
	}
}

// Status reports the supervised process state.
func (m *Manager) Status() (running bool, pid int, uptimeSec int64, lastErr string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cmd != nil && m.cmd.Process != nil && m.cmd.ProcessState == nil {
		running = true
		pid = m.cmd.Process.Pid
		uptimeSec = int64(time.Since(m.startedAt).Seconds())
	}
	return running, pid, uptimeSec, m.lastErr
}

// TailLog returns the last n lines of the Xray log file.
func (m *Manager) TailLog(n int) []string {
	if n <= 0 {
		n = 100
	}
	data, err := os.ReadFile(filepath.Join(m.Cfg.XrayLogsDir(), "xray.log"))
	if err != nil {
		return nil
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return lines
}

// Validate runs `xray run -test` against the rendered configuration when the
// binary is available. Returns (checked, message, error).
func (m *Manager) Validate(ctx context.Context, configBytes []byte) (bool, string, error) {
	bin := m.DetectBinary()
	if _, err := os.Stat(bin); err != nil {
		return false, "xray binary not available; structural validation only", nil
	}
	tmp, err := os.CreateTemp("", "amir-panel-validate-*.json")
	if err != nil {
		return false, "", err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if _, err := tmp.Write(configBytes); err != nil {
		tmp.Close()
		return false, "", err
	}
	if err := tmp.Close(); err != nil {
		return false, "", err
	}
	cctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(cctx, bin, "run", "-test", "-c", tmpPath)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err = cmd.Run()
	msg := strings.TrimSpace(out.String())
	if err != nil {
		if strings.Contains(msg, "flag provided but not defined") {
			return false, "installed xray does not support `run -test`; structural validation only", nil
		}
		return false, msg, fmt.Errorf("xray rejected the configuration: %s", msg)
	}
	return true, msg, nil
}

// ApplyConfig backs up the current managed config, then writes the new one
// atomically. Restart is the caller's job so validation errors can abort
// before anything is touched.
func (m *Manager) ApplyConfig(ctx context.Context, configBytes []byte, validateFn func([]byte) (bool, string, error)) error {
	cfgPath := m.Cfg.XrayConfigPath()
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0o755); err != nil {
		return err
	}
	if ok, msg, err := validateFn(configBytes); err != nil || !ok {
		if err != nil {
			return err
		}
		return fmt.Errorf("validation failed: %s", msg)
	}
	// safety backup of the current config before overwriting
	if old, err := os.ReadFile(cfgPath); err == nil {
		bakDir := m.Cfg.XrayBackupsDir()
		_ = os.MkdirAll(bakDir, 0o755)
		_ = os.WriteFile(filepath.Join(bakDir, fmt.Sprintf("config-%s.json", time.Now().UTC().Format("20060102-150405"))), old, 0o600)
	}
	tmp, err := os.CreateTemp(filepath.Dir(cfgPath), ".config-*.json")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(configBytes); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return err
	}
	if err := os.Chmod(tmpPath, 0o600); err != nil {
		os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, cfgPath); err != nil {
		os.Remove(tmpPath)
		return err
	}
	return nil
}

// --- local system information (real /proc based metrics) -----------------

// SystemInfo holds live metrics of the host running the panel.
type SystemInfo struct {
	OSInfo    string
	Arch      string
	CPUPercent *float64
	RAMPercent *float64
	RAMTotal  *int64
	UptimeSec *int64
}

// ReadSystemInfo samples CPU/RAM/uptime from /proc (Linux only).
func ReadSystemInfo() SystemInfo {
	info := SystemInfo{OSInfo: linuxOSName(), Arch: goArch()}
	if cpu := sampleCPU(); cpu != nil {
		info.CPUPercent = cpu
	}
	totalKB, availKB, ok := readMemInfo()
	if ok {
		total := int64(totalKB) * 1024
		pct := 100 * (float64(totalKB-availKB) / float64(totalKB))
		info.RAMTotal = &total
		info.RAMPercent = &pct
	}
	if up, err := strconv.ParseFloat(firstField("/proc/uptime"), 64); err == nil {
		u := int64(up)
		info.UptimeSec = &u
	}
	return info
}

func goArch() string { return runUnameM() }

func runUnameM() string {
	out, err := exec.Command("uname", "-m").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func linuxOSName() string {
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return "unknown"
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "PRETTY_NAME=") {
			return strings.Trim(strings.TrimPrefix(line, "PRETTY_NAME="), `"`)
		}
	}
	return "unknown"
}

func firstField(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return "0"
	}
	return strings.Fields(string(data))[0]
}

func readMemInfo() (totalKB, availKB float64, ok bool) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, 0, false
	}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		switch fields[0] {
		case "MemTotal:":
			totalKB, _ = strconv.ParseFloat(fields[1], 64)
		case "MemAvailable:":
			availKB, _ = strconv.ParseFloat(fields[1], 64)
		}
	}
	return totalKB, availKB, totalKB > 0
}

// sampleCPU reads /proc/stat twice and returns the busy percentage.
func sampleCPU() *float64 {
	read := func() (idle, total float64) {
		data, err := os.ReadFile("/proc/stat")
		if err != nil {
			return 0, 0
		}
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "cpu ") {
				fields := strings.Fields(line)[1:]
				for i, f := range fields {
					v, _ := strconv.ParseFloat(f, 64)
					total += v
					if i == 3 { // idle
						idle = v
					}
				}
				break
			}
		}
		return idle, total
	}
	idle1, total1 := read()
	time.Sleep(200 * time.Millisecond)
	idle2, total2 := read()
	if total2 <= total1 {
		return nil
	}
	pct := 100 * (1 - (idle2-idle1)/(total2-total1))
	return &pct
}

// CountProcessConns counts established TCP sockets owned by pid by matching
// /proc/<pid>/fd socket inodes against /proc/net/tcp{,6}. Returns (count, false)
// when it cannot be determined.
func CountProcessConns(pid int) (int64, bool) {
	if pid <= 0 {
		return 0, false
	}
	inodes := map[string]bool{}
	fdDir := fmt.Sprintf("/proc/%d/fd", pid)
	entries, err := os.ReadDir(fdDir)
	if err != nil {
		return 0, false
	}
	for _, e := range entries {
		link, err := os.Readlink(filepath.Join(fdDir, e.Name()))
		if err != nil {
			continue
		}
		// socket:[12345]
		if strings.HasPrefix(link, "socket:[") && strings.HasSuffix(link, "]") {
			inodes[strings.TrimSuffix(strings.TrimPrefix(link, "socket:["), "]")] = true
		}
	}
	if len(inodes) == 0 {
		return 0, false
	}
	var count int64
	for _, f := range []string{"/proc/net/tcp", "/proc/net/tcp6"} {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		for i, line := range strings.Split(string(data), "\n") {
			if i == 0 || !strings.Contains(line, ":") {
				continue
			}
			fields := strings.Fields(line)
			// sl local remote st ... inode
			if len(fields) < 10 {
				continue
			}
			if fields[3] != "01" { // TCP_ESTABLISHED
				continue
			}
			if inodes[fields[9]] {
				count++
			}
		}
	}
	return count, true
}
