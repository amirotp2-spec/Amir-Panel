package xray

import (
	"encoding/json"
	"strings"
	"testing"

	"amirpanel/internal/models"
)

func rendered(t *testing.T, node *models.Node, inbounds []models.Inbound, clients map[int64][]models.Client) map[string]any {
	t.Helper()
	buf, problems, err := Render(node, inbounds, clients,
		[]models.Outbound{}, []models.RoutingRule{}, "warning", 15490)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if len(problems) != 0 {
		t.Fatalf("unexpected problems: %v", problems)
	}
	var cfg map[string]any
	if err := json.Unmarshal(buf, &cfg); err != nil {
		t.Fatalf("rendered config not JSON: %v", err)
	}
	return cfg
}

func TestRenderIncludesStatsAPI(t *testing.T) {
	cfg := rendered(t, testNode(), []models.Inbound{*testInbound()},
		map[int64][]models.Client{1: {}})
	// api infra must be present so the panel can read statistics
	if _, ok := cfg["stats"]; !ok {
		t.Fatal("stats block missing")
	}
	if _, ok := cfg["api"]; !ok {
		t.Fatal("api block missing")
	}
	inbounds := cfg["inbounds"].([]any)
	var apiFound bool
	for _, e := range inbounds {
		ib := e.(map[string]any)
		if ib["tag"] == "api" && ib["protocol"] == "dokodemo-door" {
			apiFound = true
			if ib["listen"] != "127.0.0.1" {
				t.Fatal("api inbound must bind 127.0.0.1 only")
			}
		}
	}
	if !apiFound {
		t.Fatal("api inbound missing")
	}
	rules := cfg["routing"].(map[string]any)["rules"].([]any)
	first := rules[0].(map[string]any)
	if first["outboundTag"] != "api" {
		t.Fatal("api routing rule must be first")
	}
}

func TestRenderDisabledInboundAndClientsExcluded(t *testing.T) {
	in := testInbound()
	in.Enabled = false
	cfg := rendered(t, testNode(), []models.Inbound{*in}, nil)
	inbounds := cfg["inbounds"].([]any)
	if len(inbounds) != 1 { // only the api inbound
		t.Fatalf("disabled inbound should be excluded, got %d inbounds", len(inbounds))
	}
}

func TestRenderDisabledClientNotEmitted(t *testing.T) {
	c := testClient()
	c.Enabled = false
	cfg := rendered(t, testNode(), []models.Inbound{*testInbound()}, map[int64][]models.Client{1: {*c}})
	inbounds := cfg["inbounds"].([]any)
	userInbound := inbounds[0].(map[string]any)
	clients := userInbound["settings"].(map[string]any)["clients"].([]any)
	if len(clients) != 0 {
		t.Fatal("disabled client must not be rendered into the running config")
	}
}

func TestRenderEnabledClientEmitted(t *testing.T) {
	cfg := rendered(t, testNode(), []models.Inbound{*testInbound()},
		map[int64][]models.Client{1: {*testClient()}})
	inbounds := cfg["inbounds"].([]any)
	userInbound := inbounds[0].(map[string]any)
	clients := userInbound["settings"].(map[string]any)["clients"].([]any)
	if len(clients) != 1 {
		t.Fatalf("expected 1 client, got %d", len(clients))
	}
	cl := clients[0].(map[string]any)
	if cl["id"] != testClient().UUID || cl["email"] != "alice@panel" {
		t.Fatalf("client fields wrong: %v", cl)
	}
	if userInbound["settings"].(map[string]any)["decryption"] != "none" {
		t.Fatal("vless decryption must be none")
	}
}

func TestRenderDuplicateTagDetected(t *testing.T) {
	in1, in2 := testInbound(), testInbound()
	in2.Port = 8443
	_, problems, err := Render(testNode(), []models.Inbound{*in1, *in2}, nil,
		[]models.Outbound{}, []models.RoutingRule{}, "warning", 15490)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	found := false
	for _, p := range problems {
		if strings.Contains(p, "duplicate inbound tag") {
			found = true
		}
	}
	if !found {
		t.Fatalf("duplicate tag not detected: %v", problems)
	}
}

func TestRenderTrojanPasswordAndStream(t *testing.T) {
	in := testInbound()
	in.Protocol = "trojan"
	in.Network = "grpc"
	in.ServiceName = "grpcsvc"
	cfg := rendered(t, testNode(), []models.Inbound{*in}, map[int64][]models.Client{1: {*testClient()}})
	inbounds := cfg["inbounds"].([]any)
	ib := inbounds[0].(map[string]any)
	clients := ib["settings"].(map[string]any)["clients"].([]any)[0].(map[string]any)
	if clients["password"] != testClient().UUID {
		t.Fatal("trojan client must use the uuid as password")
	}
	stream := ib["streamSettings"].(map[string]any)
	if stream["network"] != "grpc" || stream["grpcSettings"].(map[string]any)["serviceName"] != "grpcsvc" {
		t.Fatalf("grpc stream wrong: %v", stream)
	}
}

func TestValidateInboundProblems(t *testing.T) {
	in := testInbound()
	in.CertFile = ""
	in.KeyFile = ""
	errs := ValidateInbound(in)
	if len(errs) == 0 || !strings.Contains(strings.Join(errs, "; "), "TLS requires") {
		t.Fatalf("missing TLS certs should be rejected: %v", errs)
	}

	in.Security = "reality"
	in.Network = "tcp"
	in.CertFile = "x"
	in.KeyFile = "y"
	errs = ValidateInbound(in)
	if !strings.Contains(strings.Join(errs, "; "), "Reality requires a dest") {
		t.Fatalf("reality without dest should be rejected: %v", errs)
	}

	in.RealityDest = "example.com:443"
	in.RealityPriv = "privkey"
	errs = ValidateInbound(in)
	if strings.Contains(strings.Join(errs, "; "), "Reality") {
		t.Fatalf("valid reality inbound should pass: %v", errs)
	}

	in.Port = 0
	if errs := ValidateInbound(in); len(errs) == 0 {
		t.Fatal("port 0 should be rejected")
	}
}

func TestValidateClient(t *testing.T) {
	in := testInbound()
	c := testClient()
	if errs := ValidateClient(c, in); len(errs) != 0 {
		t.Fatalf("valid client rejected: %v", errs)
	}
	c.Email = "bad email with spaces"
	if errs := ValidateClient(c, in); len(errs) == 0 {
		t.Fatal("email with spaces should be rejected")
	}
	c.Email = "alice@panel"
	c.UUID = "short"
	if errs := ValidateClient(c, in); len(errs) == 0 {
		t.Fatal("invalid uuid should be rejected")
	}
	in.Security = "none"
	c.UUID = testClient().UUID
	c.Flow = "xtls-rprx-vision"
	if errs := ValidateClient(c, in); len(errs) == 0 || !strings.Contains(errs[0], "Reality") {
		t.Fatal("flow without reality should be rejected")
	}
}

func TestValidateRuleNeedsMatcher(t *testing.T) {
	r := models.RoutingRule{OutboundTag: "direct"}
	if errs := ValidateRule(&r, map[string]bool{"direct": true}); len(errs) == 0 {
		t.Fatal("empty rule should be rejected")
	}
	r.IPsJSON = `["10.0.0.0/8"]`
	if errs := ValidateRule(&r, map[string]bool{"direct": true}); len(errs) != 0 {
		t.Fatalf("rule with ip matcher rejected: %v", errs)
	}
	r.OutboundTag = "nonexistent"
	if errs := ValidateRule(&r, map[string]bool{"direct": true}); len(errs) == 0 {
		t.Fatal("unknown outbound tag should be rejected")
	}
}
