package xray

import (
	"encoding/base64"
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"amirpanel/internal/models"
)

func testNode() *models.Node {
	return &models.Node{ID: 1, Name: "Test Node", Address: "10.0.0.5", PublicAddr: "vpn.example.com", Enabled: true}
}

func testInbound() *models.Inbound {
	return &models.Inbound{
		ID: 1, NodeID: 1, Name: "vless-ws", Tag: "in-vless", Protocol: "vless",
		Listen: "0.0.0.0", Port: 443, Network: "ws", Security: "tls",
		SNI: "vpn.example.com", HostHeader: "cdn.example.com", Path: "/vlpath",
		CertFile: "/etc/ssl/full.pem", KeyFile: "/etc/ssl/key.pem",
		Sniffing: true, Enabled: true,
	}
}

func testClient() *models.Client {
	return &models.Client{ID: 1, InboundID: 1, Name: "alice", Email: "alice@panel",
		UUID: "11111111-2222-3333-4444-555555555555", Enabled: true}
}

func TestNewUUIDFormat(t *testing.T) {
	for i := 0; i < 20; i++ {
		u, err := NewUUID()
		if err != nil {
			t.Fatalf("uuid: %v", err)
		}
		re := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
		if !re.MatchString(u) {
			t.Fatalf("uuid %q is not a valid v4 uuid", u)
		}
	}
}

func TestRealityKeypairMatchesX25519(t *testing.T) {
	pub, priv, err := RealityKeypair()
	if err != nil {
		t.Fatalf("keypair: %v", err)
	}
	if RealityPublicFromPrivate(priv) != pub {
		t.Fatal("derived public key does not match generated pair")
	}
	if RealityPublicFromPrivate("not-base64!!") != "" {
		t.Fatal("invalid private key should yield empty public key")
	}
}

func TestBuildVLESSTLSWSLink(t *testing.T) {
	link, err := BuildShareLink(testNode(), testInbound(), testClient())
	if err != nil {
		t.Fatalf("share link: %v", err)
	}
	if !strings.HasPrefix(link, "vless://11111111-2222-3333-4444-555555555555@vpn.example.com:443?") {
		t.Fatalf("unexpected link start: %s", link)
	}
	for _, want := range []string{
		"type=ws", "path=%2Fvlpath", "host=cdn.example.com",
		"security=tls", "sni=vpn.example.com", "fp=chrome",
	} {
		if !strings.Contains(link, want) {
			t.Fatalf("link missing %s: %s", want, link)
		}
	}
	if strings.Contains(link, "encryption=gcm") {
		t.Fatal("vless encryption must be none")
	}
}

func TestBuildVLESSRealityTCP(t *testing.T) {
	in := testInbound()
	in.Network = "tcp"
	in.Security = "reality"
	in.RealityDest = "www.microsoft.com:443"
	in.RealityPriv = "cGobLnkMpaWdce9Y6mF8VV-RIq-GfB0vatYLZyxcV8s"
	in.RealityShort = "0123ab"
	link, err := BuildShareLink(testNode(), in, testClient())
	if err != nil {
		t.Fatalf("share link: %v", err)
	}
	if !strings.Contains(link, "security=reality") || !strings.Contains(link, "pbk=") {
		t.Fatalf("reality params missing: %s", link)
	}
	if !strings.Contains(link, "sid=0123ab") {
		t.Fatalf("short id missing: %s", link)
	}
	if !strings.Contains(link, "type=tcp") {
		t.Fatalf("network missing: %s", link)
	}
}

func TestBuildTrojanLink(t *testing.T) {
	in := testInbound()
	in.Protocol = "trojan"
	link, err := BuildShareLink(testNode(), in, testClient())
	if err != nil {
		t.Fatalf("share link: %v", err)
	}
	if !strings.HasPrefix(link, "trojan://11111111-2222-3333-4444-555555555555@") {
		t.Fatalf("trojan link should use uuid as password: %s", link)
	}
}

func TestBuildVMESSLinkIsBase64JSON(t *testing.T) {
	in := testInbound()
	in.Protocol = "vmess"
	link, err := BuildShareLink(testNode(), in, testClient())
	if err != nil {
		t.Fatalf("share link: %v", err)
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(link, "vmess://"))
	if err != nil {
		t.Fatalf("vmess payload not valid base64: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("vmess payload not valid JSON: %v", err)
	}
	if m["add"] != "vpn.example.com" || m["port"] != "443" || m["id"] != testClient().UUID ||
		m["net"] != "ws" || m["tls"] != "tls" || m["ps"] != "alice" {
		t.Fatalf("vmess fields wrong: %s", string(raw))
	}
}

func TestHostForPrefersPublicAddr(t *testing.T) {
	n := testNode()
	if HostFor(n) != "vpn.example.com" {
		t.Fatal("public_addr should win")
	}
	n.PublicAddr = ""
	if HostFor(n) != "10.0.0.5" {
		t.Fatal("address should be fallback")
	}
}
