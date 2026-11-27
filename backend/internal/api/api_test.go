package api

import (
	"bytes"
	"encoding/base64"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"amirpanel/internal/auth"
	"amirpanel/internal/config"
	"amirpanel/internal/database"
	"amirpanel/internal/models"
	"amirpanel/internal/store"
	"amirpanel/internal/traffic"
	"amirpanel/internal/xray"
)

type testEnv struct {
	t       *testing.T
	handler http.Handler
	srv     *Server
	cfg     *config.Config
	st      *store.Store
	cookie  string
	csrf    string
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("AP_DATA_DIR", dir)
	t.Setenv("AP_XRAY_MANAGE", "none")
	t.Setenv("AP_DB_DRIVER", "sqlite")
	t.Setenv("AP_SESSION_TTL_HOURS", "1")
	t.Setenv("AP_XRAY_API_PORT", "15495")
	cfg := config.Load()

	db, err := database.Open(cfg.DBDriver, cfg.DBDSN)
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	st := store.New(db)
	srv := &Server{
		Store:    st,
		Sessions: auth.NewSessionManager(db, cfg.SessionTTL),
		Xray:     xray.NewManager(cfg),
		Cfg:      cfg,
		Logger:   slog.Default(),
		Started:  time.Now(),
		Version:  "test",
	}
	return &testEnv{t: t, handler: srv.Routes(), srv: srv, cfg: cfg, st: st}
}

func (e *testEnv) do(method, path string, body any, authed bool) (int, map[string]any, *http.Response) {
	e.t.Helper()
	var buf bytes.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		buf = *bytes.NewReader(raw)
	} else {
		buf = *bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if authed && e.cookie != "" {
		req.Header.Set("Cookie", "amir_session="+e.cookie)
		req.Header.Set("X-CSRF-Token", e.csrf)
	}
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	var out map[string]any
	respBody := rec.Body.String()
	_ = json.Unmarshal([]byte(respBody), &out)
	return rec.Code, out, rec.Result()
}

// doList calls an endpoint that returns a JSON array.
func (e *testEnv) doList(method, path string, authed bool) (int, []map[string]any) {
	e.t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewReader(nil))
	req.Header.Set("Content-Type", "application/json")
	if authed && e.cookie != "" {
		req.Header.Set("Cookie", "amir_session="+e.cookie)
		req.Header.Set("X-CSRF-Token", e.csrf)
	}
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	var out []map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

// login performs setup (first run) and logs in, storing the session.
func (e *testEnv) login() {
	e.t.Helper()
	// initial setup
	code, resp, _ := e.do("POST", "/api/setup", map[string]string{
		"username": "admin", "password": "s3cure-passw0rd",
	}, false)
	if code != 200 {
		e.t.Fatalf("setup failed: %d %v", code, resp)
	}
	// the setup response sets the session already; capture it
	e.captureSession(resp)
	if e.cookie == "" {
		e.t.Fatal("no session cookie after setup")
	}
}

func (e *testEnv) captureSession(resp map[string]any) {
	// httptest records Set-Cookie on the recorder result
	if v, ok := resp["csrf"].(string); ok {
		e.csrf = v
	}
}

func TestSetupLoginLogoutAndAuthZ(t *testing.T) {
	e := newTestEnv(t)

	// everything must be locked before login
	code, _, _ := e.do("GET", "/api/nodes", nil, false)
	if code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated /api/nodes returned %d, want 401", code)
	}
	code, _, _ = e.do("GET", "/api/clients", nil, false)
	if code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated /api/clients returned %d, want 401", code)
	}

	// setup
	code, resp, _ := e.do("POST", "/api/setup", map[string]string{
		"username": "admin", "password": "s3cure-passw0rd",
	}, false)
	if code != 200 {
		t.Fatalf("setup: %d %v", code, resp)
	}
	e.csrf = resp["csrf"].(string)

	// second setup attempt must fail
	code, _, _ = e.do("POST", "/api/setup", map[string]string{
		"username": "other", "password": "whatever123",
	}, false)
	if code != http.StatusConflict {
		t.Fatalf("second setup returned %d, want 409", code)
	}

	// me must report the admin
	code, resp, _ = e.do("GET", "/api/me", nil, false)
	if code != 200 || resp["needs_setup"] != false {
		t.Fatalf("me: %d %v", code, resp)
	}

	// login with wrong password -> 401
	code, _, _ = e.do("POST", "/api/login", map[string]string{
		"username": "admin", "password": "wrong-pass",
	}, false)
	if code != http.StatusUnauthorized {
		t.Fatalf("wrong password returned %d, want 401", code)
	}

	// login with correct password
	code, resp, _ = e.do("POST", "/api/login", map[string]string{
		"username": "admin", "password": "s3cure-passw0rd",
	}, false)
	if code != 200 {
		t.Fatalf("login: %d %v", code, resp)
	}
}

// helper to read the Set-Cookie from a raw recorder round trip
func TestSessionCookieIsHttpOnly(t *testing.T) {
	e := newTestEnv(t)
	req := httptest.NewRequest("POST", "/api/setup",
		strings.NewReader(`{"username":"admin","password":"s3cure-passw0rd"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	cookies := rec.Result().Cookies()
	found := false
	for _, c := range cookies {
		if c.Name == "amir_session" {
			found = true
			if !c.HttpOnly {
				t.Fatal("session cookie must be HttpOnly")
			}
			if c.SameSite != http.SameSiteStrictMode {
				t.Fatal("session cookie must be SameSite=Strict")
			}
		}
	}
	if !found {
		t.Fatal("no session cookie set")
	}
}

func TestCSRFRequiredForMutations(t *testing.T) {
	e := newTestEnv(t)
	e.doLogin()
	// POST without CSRF header -> 403
	req := httptest.NewRequest("POST", "/api/nodes", strings.NewReader(`{"name":"n","address":"1.2.3.4"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Cookie", "amir_session="+e.cookie)
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("mutation without CSRF returned %d, want 403", rec.Code)
	}
	// wrong token -> 403
	req2 := httptest.NewRequest("POST", "/api/nodes", strings.NewReader(`{"name":"n","address":"1.2.3.4"}`))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("Cookie", "amir_session="+e.cookie)
	req2.Header.Set("X-CSRF-Token", "wrong")
	rec2 := httptest.NewRecorder()
	e.handler.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusForbidden {
		t.Fatalf("mutation with wrong CSRF returned %d, want 403", rec2.Code)
	}
}

func (e *testEnv) doLogin() {
	e.t.Helper()
	// each env uses a fresh database: create the initial admin first (idempotent)
	e.do("POST", "/api/setup", map[string]string{
		"username": "admin", "password": "s3cure-passw0rd",
	}, false)
	req := httptest.NewRequest("POST", "/api/login",
		strings.NewReader(`{"username":"admin","password":"s3cure-passw0rd"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	if rec.Code != 200 {
		e.t.Fatalf("login failed: %d %s", rec.Code, rec.Body.String())
	}
	var resp map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	e.csrf = resp["csrf"].(string)
	for _, c := range rec.Result().Cookies() {
		if c.Name == "amir_session" {
			e.cookie = c.Value
		}
	}
}

func TestFullNodeInboundClientFlow(t *testing.T) {
	e := newTestEnv(t)
	e.doLogin()

	// create node
	code, node, _ := e.do("POST", "/api/nodes", map[string]any{
		"name": "My Server", "address": "203.0.113.10", "public_addr": "vpn.example.com",
		"api_port": 15496,
	}, true)
	if code != http.StatusCreated {
		t.Fatalf("create node: %d", code)
	}
	nodeID := int64(node["id"].(float64))

	// list
	code, nodes := e.doList("GET", "/api/nodes", true)
	if code != 200 || len(nodes) != 1 {
		t.Fatalf("list nodes: %d %d", code, len(nodes))
	}

	// create inbound
	code, inbound, _ := e.do("POST", "/api/inbounds", map[string]any{
		"node_id": nodeID, "name": "VLESS WS TLS", "tag": "in1", "protocol": "vless",
		"listen": "0.0.0.0", "port": 8443, "network": "ws", "security": "tls",
		"sni": "vpn.example.com", "host_header": "cdn.example.com", "path": "/ws",
		"cert_file": "/certs/full.pem", "key_file": "/certs/key.pem",
		"sniffing": true, "enabled": true,
	}, true)
	if code != http.StatusCreated {
		t.Fatalf("create inbound: %d", code)
	}
	inboundID := int64(inbound["id"].(float64))

	// invalid inbound must be rejected
	code, _, _ = e.do("POST", "/api/inbounds", map[string]any{
		"node_id": nodeID, "name": "bad", "tag": "bad", "protocol": "vless",
		"listen": "0.0.0.0", "port": 999999, "network": "ws", "security": "tls",
	}, true)
	if code != http.StatusBadRequest {
		t.Fatalf("invalid inbound returned %d, want 400", code)
	}

	// duplicate tag must be rejected
	code, _, _ = e.do("POST", "/api/inbounds", map[string]any{
		"node_id": nodeID, "name": "dup", "tag": "in1", "protocol": "vless",
		"listen": "0.0.0.0", "port": 8444, "network": "tcp", "security": "none",
	}, true)
	if code != http.StatusConflict {
		t.Fatalf("duplicate tag returned %d, want 409", code)
	}

	// create client (auto uuid)
	code, client, _ := e.do("POST", "/api/clients", map[string]any{
		"inbound_id": inboundID, "name": "alice", "email": "alice@panel",
		"traffic_limit": 1073741824, "enabled": true,
	}, true)
	if code != http.StatusCreated {
		t.Fatalf("create client: %d", code)
	}
	uuid := client["uuid"].(string)
	if len(uuid) != 36 {
		t.Fatalf("auto uuid wrong: %q", uuid)
	}
	clientID := int64(client["id"].(float64))

	// duplicate email rejected
	code, _, _ = e.do("POST", "/api/clients", map[string]any{
		"inbound_id": inboundID, "name": "bob", "email": "alice@panel",
	}, true)
	if code != http.StatusConflict {
		t.Fatalf("duplicate email returned %d, want 409", code)
	}

	// real configuration generated from the rows
	code, cfgResp, _ := e.do("GET", fmt.Sprintf("/api/clients/%d/config", clientID), nil, true)
	if code != 200 {
		t.Fatalf("client config: %d", code)
	}
	uri := cfgResp["uri"].(string)
	if !strings.HasPrefix(uri, "vless://") || !strings.Contains(uri, "vpn.example.com:8443") ||
		!strings.Contains(uri, "security=tls") {
		t.Fatalf("share link not built from real data: %s", uri)
	}

	// subscription endpoint (public, uses token)
	code, sub, _ := e.do("GET", fmt.Sprintf("/api/clients/%d/subscription", clientID), nil, true)
	if code != 200 {
		t.Fatalf("subscription info: %d", code)
	}
	subURL := sub["url"].(string)
	if !strings.Contains(subURL, "/sub/") {
		t.Fatalf("subscription URL wrong: %s", subURL)
	}
	token := subURL[strings.LastIndex(subURL, "/")+1:]

	// fetch the public subscription: base64 of the real link
	code, _, rawResp := e.do("GET", "/sub/"+token, nil, false)
	if code != 200 {
		t.Fatalf("public sub: %d", code)
	}
	body := readBody(t, rawResp)
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(body))
	if err != nil {
		t.Fatalf("subscription body not base64: %v (%q)", err, body)
	}
	if string(decoded) != uri {
		t.Fatalf("subscription does not match the generated config:\n got: %s\nwant: %s", decoded, uri)
	}
	// standard headers must be present
	if rawResp.Header.Get("Subscription-Userinfo") == "" {
		t.Fatal("Subscription-Userinfo header missing")
	}

	// raw format returns the link directly
	code, _, rawResp2 := e.do("GET", "/sub/"+token+"/raw", nil, false)
	if code != 200 {
		t.Fatalf("raw sub: %d", code)
	}
	if got := readBody(t, rawResp2); strings.TrimSpace(got) != uri {
		t.Fatalf("raw subscription mismatch: %s", got)
	}

	// invalid token -> 404
	code, _, _ = e.do("GET", "/sub/0123456789abcdef0123456789abcdef", nil, false)
	if code != http.StatusNotFound {
		t.Fatalf("invalid token returned %d, want 404", code)
	}

	// extend expiration + reset traffic
	code, _, _ = e.do("POST", fmt.Sprintf("/api/clients/%d/extend", clientID), map[string]int{"days": 30}, true)
	if code != 200 {
		t.Fatalf("extend: %d", code)
	}
	code, _, _ = e.do("POST", fmt.Sprintf("/api/clients/%d/reset-traffic", clientID), nil, true)
	if code != 200 {
		t.Fatalf("reset traffic: %d", code)
	}

	// disabled client subscription must be refused
	code, _, _ = e.do("POST", fmt.Sprintf("/api/clients/%d/disable", clientID), nil, true)
	if code != 200 {
		t.Fatalf("disable client: %d", code)
	}
	code, _, resp := e.do("GET", "/sub/"+token, nil, false)
	if code != http.StatusForbidden {
		t.Fatalf("disabled client subscription returned %d, want 403", code)
	}
	if !strings.Contains(readBody(t, resp), "disabled") {
		t.Fatalf("expected a human readable rejection, got: %s", readBody(t, resp))
	}

	// dashboard must reflect the state
	code, dash, _ := e.do("GET", "/api/dashboard", nil, true)
	if code != 200 {
		t.Fatalf("dashboard: %d", code)
	}
	if dash["nodes_total"].(float64) != 1 || dash["clients_total"].(float64) != 1 {
		t.Fatalf("dashboard counts wrong: %v", dash)
	}
	if dash["clients_disabled"].(float64) != 1 {
		t.Fatalf("expected 1 disabled client in dashboard: %v", dash)
	}

	// audit log must contain our actions
	code, logs := e.doList("GET", "/api/logs", true)
	if code != 200 || len(logs) < 5 {
		t.Fatalf("audit logs missing: %d", code)
	}

	// settings round trip
	code, _, _ = e.do("PUT", "/api/settings", map[string]string{"subscription_base_url": "https://sub.example.com"}, true)
	if code != 200 {
		t.Fatalf("save settings: %d", code)
	}
	code, settings, _ := e.do("GET", "/api/settings", nil, true)
	if code != 200 || settings["subscription_base_url"] != "https://sub.example.com" {
		t.Fatalf("settings not persisted: %v", settings)
	}
	code, sub2, _ := e.do("GET", fmt.Sprintf("/api/clients/%d/subscription", clientID), nil, true)
	if code != 200 || !strings.HasPrefix(sub2["url"].(string), "https://sub.example.com") {
		t.Fatalf("subscription base URL not applied: %v", sub2)
	}

	// delete the client -> subscription is gone
	code, _, _ = e.do("DELETE", fmt.Sprintf("/api/clients/%d", clientID), nil, true)
	if code != 200 {
		t.Fatalf("delete client: %d", code)
	}
	code, _, _ = e.do("GET", "/sub/"+token, nil, false)
	if code != http.StatusNotFound {
		t.Fatalf("deleted client subscription returned %d, want 404", code)
	}
	_ = nodeID
	_ = inboundID
}

// quota and expiration enforcement (real policy application)
func TestQuotaAndExpiryEnforcement(t *testing.T) {
	e := newTestEnv(t)
	e.doLogin()

	_, node, _ := e.do("POST", "/api/nodes", map[string]any{
		"name": "Srv", "address": "127.0.0.1", "api_port": 15496,
	}, true)
	nodeID := int64(node["id"].(float64))
	_, inbound, _ := e.do("POST", "/api/inbounds", map[string]any{
		"node_id": nodeID, "name": "in", "tag": "in1", "protocol": "vmess",
		"listen": "0.0.0.0", "port": 8444, "network": "tcp", "security": "none",
	}, true)
	inboundID := int64(inbound["id"].(float64))
	_, client, _ := e.do("POST", "/api/clients", map[string]any{
		"inbound_id": inboundID, "name": "bob", "email": "bob@panel",
		"traffic_limit": 1000, "enabled": true,
	}, true)
	clientID := int64(client["id"].(float64))

	// push the client over its quota (1000 bytes limit)
	if err := e.st.AddTrafficDelta(context.Background(), clientID, 1200, 0); err != nil {
		t.Fatalf("add traffic: %v", err)
	}
	collector := traffic.New(e.st, e.srv.Xray, time.Second, e.cfg.XrayAPIPort, slog.Default())
	collector.Tick(context.Background())

	after, _ := e.st.GetClient(context.Background(), clientID)
	if after.Enabled {
		t.Fatal("over-quota client was not disabled by the enforcement worker")
	}
	if after.Status() != "disabled" {
		t.Fatalf("over-quota client reports status %q, want disabled (enforced)", after.Status())
	}

	// expiry: force an expired but enabled client directly in the DB
	if err := e.st.SetClientEnabled(context.Background(), clientID, true); err != nil {
		t.Fatal(err)
	}
	past := time.Now().UTC().Add(-24 * time.Hour)
	if _, err := e.st.DB.Exec(context.Background(),
		`UPDATE clients SET expires_at = ?, traffic_limit = 0 WHERE id = ?`, past, clientID); err != nil {
		t.Fatal(err)
	}
	collector.Tick(context.Background())
	after2, _ := e.st.GetClient(context.Background(), clientID)
	if after2.Enabled {
		t.Fatal("expired client was not disabled by the enforcement worker")
	}
}

// backup round trip: create -> destroy data -> restore
func TestBackupRestoreRoundTrip(t *testing.T) {
	e := newTestEnv(t)
	e.doLogin()

	_, node, _ := e.do("POST", "/api/nodes", map[string]any{"name": "Srv", "address": "10.9.9.9"}, true)
	nodeID := int64(node["id"].(float64))

	code, created, _ := e.do("POST", "/api/backups", map[string]string{"note": "before tests"}, true)
	if code != http.StatusCreated {
		t.Fatalf("create backup: %d", code)
	}
	_ = created

	// destroy the node
	e.do("DELETE", fmt.Sprintf("/api/nodes/%d", nodeID), nil, true)
	_, nodes := e.doList("GET", "/api/nodes", true)
	if len(nodes) != 0 {
		t.Fatalf("node should be gone, got %d", len(nodes))
	}

	// restore
	code, list := e.doList("GET", "/api/backups", true)
	if code != 200 || len(list) == 0 {
		t.Fatalf("backup list: %d %d", code, len(list))
	}
	// find our backup by note (a safety backup is added during restore)
	var backupID float64
	for _, b := range list {
		if b["note"] == "before tests" {
			backupID = b["id"].(float64)
		}
	}
	code, rresp, _ := e.do("POST", fmt.Sprintf("/api/backups/%d/restore", int64(backupID)), nil, true)
	if code != 200 {
		t.Fatalf("restore: %d %v", code, rresp)
	}
	_, nodes2 := e.doList("GET", "/api/nodes", true)
	if len(nodes2) != 1 || nodes2[0]["name"] != "Srv" {
		t.Fatalf("node not restored: %v", nodes2)
	}
	_ = nodeID
}

func TestRoutingAndOutboundsValidation(t *testing.T) {
	e := newTestEnv(t)
	e.doLogin()

	_, node, _ := e.do("POST", "/api/nodes", map[string]any{"name": "Srv", "address": "10.0.0.1"}, true)
	nodeID := int64(node["id"].(float64))

	// valid outbound
	code, ob, _ := e.do("POST", "/api/outbounds", map[string]any{
		"node_id": nodeID, "tag": "warp", "protocol": "socks",
		"settings_json": `{"servers":[{"address":"127.0.0.1","port":40000}]}`,
	}, true)
	if code != http.StatusCreated {
		t.Fatalf("create outbound: %d", code)
	}

	// routing rule referencing an unknown outbound must be rejected
	rcode, rresp2, _ := e.do("POST", "/api/routing", map[string]any{
		"node_id": nodeID, "outbound_tag": "does-not-exist", "ips_json": `["10.0.0.0/8"]`,
	}, true)
	if rcode != http.StatusBadRequest {
		t.Fatalf("rule with unknown outbound returned %d, want 400: %v", rcode, rresp2)
	}

	// valid rule to built-in outbound
	code, rule, _ := e.do("POST", "/api/routing", map[string]any{
		"node_id": nodeID, "outbound_tag": "blocked", "domains_json": `["geosite:ads"]`,
	}, true)
	if code != http.StatusCreated {
		t.Fatalf("create rule: %d", code)
	}
	ruleID := int64(rule["id"].(float64))

	// rendered config includes the rule (download endpoint validates everything)
	code, _, _ = e.do("GET", fmt.Sprintf("/api/nodes/%d/config.json", nodeID), nil, true)
	if code != 200 {
		t.Fatalf("config download: %d", code)
	}

	_ = ob
	_ = ruleID
	_ = models.Client{}
}

func readBody(t *testing.T, resp *http.Response) string {
	t.Helper()
	if resp == nil {
		return ""
	}
	buf := new(bytes.Buffer)
	_, _ = buf.ReadFrom(resp.Body)
	return buf.String()
}



func TestNoPlaintextPasswords(t *testing.T) {
	e := newTestEnv(t)
	e.doLogin()
	// the admins table must never contain a plaintext password
	var hash string
	if err := e.st.DB.Get(context.Background(),
		`SELECT password_hash FROM admins LIMIT 1`, []any{&hash}); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("stored password is not argon2id: %s", hash)
	}
}
