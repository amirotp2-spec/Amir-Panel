package xray

import (
	"bytes"
	"context"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestStatsRequestMarshal(t *testing.T) {
	req := &StatsRequest{Pattern: "", Reset: true}
	b, err := req.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	// field 2 (reset=true) => tag 0x10 followed by 0x01
	if !bytes.Equal(b, []byte{0x10, 0x01}) {
		t.Fatalf("unexpected bytes: %x", b)
	}
	req.Pattern = "user>>>"
	b, _ = req.Marshal()
	// 0x0A (field1, len-delim) len=7 ... then reset
	if b[0] != 0x0A || b[1] != 0x07 || !bytes.Contains(b, []byte("user>>>")) || b[len(b)-2] != 0x10 {
		t.Fatalf("unexpected bytes: %x", b)
	}
}

func TestStatsResponseUnmarshalRoundTrip(t *testing.T) {
	// build a StatsResponse with two Stats by hand: each Stat is its own
	// length-delimited repeated field 1
	var buf bytes.Buffer
	stat := func(name string, value int64) []byte {
		var b []byte
		b = append(b, 0x0A) // field 1 (name)
		b = append(b, byte(len(name)))
		b = append(b, name...)
		b = append(b, 0x10) // field 2 (value)
		b = append(b, encodeVarint(uint64(value))...)
		return b
	}
	wrapStat := func(inner []byte) []byte {
		out := []byte{0x0A}
		out = append(out, encodeVarint(uint64(len(inner)))...)
		return append(out, inner...)
	}
	body := append(
		wrapStat(stat("user>>>a>>>traffic>>>uplink", 12345)),
		wrapStat(stat("user>>>a>>>traffic>>>downlink", 999))...,
	)
	buf.Write(body)

	resp := &StatsResponse{}
	if err := resp.Unmarshal(buf.Bytes()); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(resp.Stat) != 2 {
		t.Fatalf("expected 2 stats, got %d", len(resp.Stat))
	}
	if resp.Stat[0].Name != "user>>>a>>>traffic>>>uplink" || resp.Stat[0].Value != 12345 {
		t.Fatalf("stat0 wrong: %+v", resp.Stat[0])
	}
	if resp.Stat[1].Value != 999 {
		t.Fatalf("stat1 wrong: %+v", resp.Stat[1])
	}
}

func TestParseUserStats(t *testing.T) {
	stats := []Stat{
		{Name: "user>>>alice>>>traffic>>>uplink", Value: 100},
		{Name: "user>>>alice>>>traffic>>>downlink", Value: 250},
		{Name: "inbound>>>in1>>>traffic>>>uplink", Value: 1},
		{Name: "garbage", Value: 5},
	}
	out := ParseUserStats(stats)
	v, ok := out["alice"]
	if !ok || v[0] != 100 || v[1] != 250 {
		t.Fatalf("alice stats wrong: %v", out)
	}
	if len(out) != 1 {
		t.Fatalf("non-user counters must be ignored: %v", out)
	}
}

// TestQueryStatsAgainstRealXray runs only when a real xray binary is available
// (environment variable XRAY_TEST_BINARY set). It starts Xray with a minimal
// config containing the stats API and queries it over gRPC.
func TestQueryStatsAgainstRealXray(t *testing.T) {
	bin := os.Getenv("XRAY_TEST_BINARY")
	if bin == "" {
		t.Skip("XRAY_TEST_BINARY not set; skipping real xray stats test")
	}
	port := 15491
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")
	cfg := `{
	  "log": {"loglevel": "warning"},
	  "stats": {},
	  "api": {"tag": "api", "services": ["StatsService"]},
	  "policy": {"levels": {"0": {"statsUserUplink": true, "statsUserDownlink": true}},
	             "system": {"statsInboundUplink": true, "statsInboundDownlink": true}},
	  "inbounds": [{"listen": "127.0.0.1", "port": ` + itoaStatic(port) + `, "protocol": "dokodemo-door",
	                "settings": {"address": "127.0.0.1"}, "tag": "api"}],
	  "outbounds": [{"protocol": "freedom", "tag": "direct"}],
	  "routing": {"rules": [{"inboundTag": ["api"], "outboundTag": "api"}]}
	}`
	if err := os.WriteFile(cfgPath, []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, "run", "-c", cfgPath)
	if err := cmd.Start(); err != nil {
		t.Fatalf("start xray: %v", err)
	}
	defer func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	}()

	deadline := time.Now().Add(10 * time.Second)
	var lastErr error
	for time.Now().Before(deadline) {
		client := NewStatsClient(net.JoinHostPort("127.0.0.1", itoaStatic(port)), false)
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		stats, err := client.QueryStats(ctx, false)
		cancel()
		if err == nil {
			// any answer (possibly empty) proves the gRPC client works
			if len(stats) > 0 && !strings.Contains(stats[0].Name, ">>>") {
				t.Fatalf("unexpected counter name %q", stats[0].Name)
			}
			return
		}
		lastErr = err
		time.Sleep(300 * time.Millisecond)
	}
	t.Fatalf("stats query never succeeded: %v", lastErr)
}

func itoaStatic(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
