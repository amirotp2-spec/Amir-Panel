// Package xray implements real Xray-core integration: managed configuration
// rendering, structural + binary validation, share link generation, gRPC
// statistics and process control.
package xray

import (
	"encoding/json"
	"fmt"
	"net"
	"strconv"
	"strings"

	"amirpanel/internal/models"
)

// Protocols and transports supported by the managed config renderer.
var SupportedProtocols = []string{"vless", "vmess", "trojan"}
var SupportedNetworks = []string{"tcp", "ws", "grpc", "http", "kcp", "httpupgrade"}
var SupportedSecurity = []string{"none", "tls", "reality"}

func inList(s string, list []string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// ValidateInbound performs structural validation of an inbound definition.
// It returns a list of human readable problems (empty = valid).
func ValidateInbound(i *models.Inbound) []string {
	var errs []string
	add := func(f string, a ...any) { errs = append(errs, fmt.Sprintf(f, a...)) }
	if strings.TrimSpace(i.Name) == "" {
		add("inbound name is required")
	}
	if strings.TrimSpace(i.Tag) == "" {
		add("inbound tag is required")
	}
	if !inList(i.Protocol, SupportedProtocols) {
		add("unsupported protocol %q (supported: vless, vmess, trojan)", i.Protocol)
	}
	if !inList(i.Network, SupportedNetworks) {
		add("unsupported network %q (supported: tcp, ws, grpc, http, kcp, httpupgrade)", i.Network)
	}
	if !inList(i.Security, SupportedSecurity) {
		add("unsupported security %q (supported: none, tls, reality)", i.Security)
	}
	if i.Port < 1 || i.Port > 65535 {
		add("port %d is out of range 1-65535", i.Port)
	}
	if i.Listen != "" && net.ParseIP(i.Listen) == nil {
		add("listen address %q is not a valid IP", i.Listen)
	}
	if i.Security == "tls" {
		if i.CertFile == "" || i.KeyFile == "" {
			add("TLS requires a certificate file and key file")
		}
	}
	if i.Security == "reality" {
		if i.RealityDest == "" {
			add("Reality requires a dest (target website), e.g. example.com:443")
		}
		if i.RealityPriv == "" {
			add("Reality requires a private key (generate one with the keypair tool)")
		}
		if i.SNI == "" {
			add("Reality requires an SNI / server name")
		}
		if i.Network != "tcp" {
			add("Reality is validated for network tcp (VLESS Vision); use tls for ws/grpc/http transports")
		}
	}
	if i.Network == "grpc" && i.ServiceName == "" {
		add("gRPC transport requires a serviceName")
	}
	// advanced JSON blocks must be valid JSON objects
	for name, raw := range map[string]string{"settings": i.SettingsJSON, "stream": i.StreamJSON} {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		var obj map[string]any
		if err := json.Unmarshal([]byte(trimmed), &obj); err != nil {
			add("%s JSON is not a valid JSON object: %v", name, err)
		}
	}
	return errs
}

// ValidateClient checks a client definition against its inbound.
func ValidateClient(c *models.Client, in *models.Inbound) []string {
	var errs []string
	add := func(f string, a ...any) { errs = append(errs, fmt.Sprintf(f, a...)) }
	if strings.TrimSpace(c.Name) == "" {
		add("client name is required")
	}
	if strings.TrimSpace(c.Email) == "" {
		add("client email (user id) is required")
	} else if strings.ContainsAny(c.Email, " \t\r\n\"'") {
		add("client email must be a plain identifier without spaces or quotes (it is the Xray stats user)")
	}
	if len(c.UUID) != 36 || strings.Count(c.UUID, "-") != 4 {
		add("UUID looks invalid (expected format 8-4-4-4-12)")
	}
	if c.TrafficLimit < 0 {
		add("traffic limit cannot be negative")
	}
	if in.Protocol == "vless" && c.Flow != "" && in.Security != "reality" {
		add("flow is only supported for VLESS + Reality")
	}
	return errs
}

func isEmptyJSONArr(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "[]" || trimmed == "null" {
		return true
	}
	var arr []any
	if json.Unmarshal([]byte(trimmed), &arr) != nil {
		return false
	}
	return len(arr) == 0
}

// ValidateRule checks a routing rule.
func ValidateRule(r *models.RoutingRule, knownOutbounds map[string]bool) []string {
	var errs []string
	if r.OutboundTag == "" {
		errs = append(errs, "routing rule needs an outbound tag")
	} else if knownOutbounds != nil && !knownOutbounds[r.OutboundTag] {
		errs = append(errs, "outbound tag %q does not exist on this node", r.OutboundTag)
	}
	for name, raw := range map[string]string{"domains": r.DomainsJSON, "ips": r.IPsJSON, "protocol": r.ProtocolJSON} {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || trimmed == "[]" {
			continue
		}
		var arr []any
		if err := json.Unmarshal([]byte(trimmed), &arr); err != nil {
			errs = append(errs, name+" must be a JSON array")
		}
	}
	if isEmptyJSONArr(r.DomainsJSON) && isEmptyJSONArr(r.IPsJSON) && isEmptyJSONArr(r.ProtocolJSON) &&
		r.InboundTag == "" && r.Port == "" && r.Network == "" {
		errs = append(errs, "routing rule is empty: set at least one matcher (domains, IPs, inbound, port or network)")
	}
	return errs
}

// ValidateOutbound checks an outbound definition.
func ValidateOutbound(o *models.Outbound) []string {
	var errs []string
	if strings.TrimSpace(o.Tag) == "" {
		errs = append(errs, "outbound tag is required")
	}
	if strings.TrimSpace(o.Protocol) == "" {
		errs = append(errs, "outbound protocol is required")
	}
	for name, raw := range map[string]string{"settings": o.SettingsJSON, "stream": o.StreamJSON} {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		var obj map[string]any
		if err := json.Unmarshal([]byte(trimmed), &obj); err != nil {
			errs = append(errs, name+" JSON is not a valid JSON object")
		}
	}
	return errs
}

// mergeObject merges the JSON object raw onto target (shallow, top-level keys).
func mergeObject(target map[string]any, raw string) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(trimmed), &m); err != nil {
		return // invalid JSON was already rejected by validation
	}
	for k, v := range m {
		target[k] = v
	}
}

// Render builds a complete Xray configuration for a node from the database.
// A stats/API inbound (dokodemo-door on 127.0.0.1:apiPort, tag "api") is always
// included so the panel can query traffic statistics safely.
func Render(node *models.Node, inbounds []models.Inbound, clientsByInbound map[int64][]models.Client,
	outbounds []models.Outbound, rules []models.RoutingRule, logLevel string, apiPort int) ([]byte, []string, error) {

	if apiPort < 1 || apiPort > 65535 {
		apiPort = 15490
	}

	var inJSON []any
	tagSet := map[string]bool{}
	portSet := map[int]string{}
	var problems []string

	for i := range inbounds {
		in := &inbounds[i]
		if !in.Enabled {
			continue
		}
		if tagSet[in.Tag] {
			problems = append(problems, fmt.Sprintf("duplicate inbound tag %q", in.Tag))
		}
		tagSet[in.Tag] = true
		if prev, ok := portSet[in.Port]; ok {
			problems = append(problems, fmt.Sprintf("inbound port %d used by both %q and %q", in.Port, prev, in.Tag))
		}
		portSet[in.Port] = in.Tag

		// protocol settings
		settings := map[string]any{}
		clients := make([]map[string]any, 0) // always an array, never null
		for _, c := range clientsByInbound[in.ID] {
			if !c.Enabled {
				continue
			}
			switch in.Protocol {
			case "vless":
				cl := map[string]any{"id": c.UUID, "email": c.Email}
				if c.Flow != "" {
					cl["flow"] = c.Flow
				}
				clients = append(clients, cl)
			case "vmess":
				clients = append(clients, map[string]any{"id": c.UUID, "email": c.Email})
			case "trojan":
				clients = append(clients, map[string]any{"password": c.UUID, "email": c.Email})
			}
		}
		switch in.Protocol {
		case "vless":
			settings["clients"] = clients
			settings["decryption"] = "none"
		case "vmess":
			settings["clients"] = clients
		case "trojan":
			settings["clients"] = clients
		}
		mergeObject(settings, in.SettingsJSON)

		// stream settings
		stream := map[string]any{"network": in.Network}
		switch in.Network {
		case "ws":
			ws := map[string]any{"path": in.Path}
			if in.HostHeader != "" {
				ws["headers"] = map[string]any{"Host": in.HostHeader}
			}
			stream["wsSettings"] = ws
		case "grpc":
			stream["grpcSettings"] = map[string]any{"serviceName": in.ServiceName}
		case "http":
			hs := map[string]any{"path": in.Path}
			if in.HostHeader != "" {
				hs["host"] = []string{in.HostHeader}
			}
			stream["httpSettings"] = hs
		case "httpupgrade":
			stream["httpUpgradeSettings"] = map[string]any{"path": in.Path, "host": in.HostHeader}
		case "kcp":
			kcp := map[string]any{"mtu": 1350, "tti": 50, "uplinkCapacity": 5, "downlinkCapacity": 20, "congestion": false}
			if in.Path != "" {
				kcp["seed"] = in.Path
			}
			stream["kcpSettings"] = kcp
		}
		switch in.Security {
		case "tls":
			tls := map[string]any{}
			if in.SNI != "" {
				tls["serverName"] = in.SNI
			}
			if in.CertFile != "" && in.KeyFile != "" {
				tls["certificates"] = []map[string]any{{"certificateFile": in.CertFile, "keyFile": in.KeyFile}}
			}
			stream["security"] = "tls"
			stream["tlsSettings"] = tls
		case "reality":
			rs := map[string]any{
				"show":        false,
				"dest":        in.RealityDest,
				"xver":        0,
				"privateKey":  in.RealityPriv,
				"serverNames": []string{in.SNI},
			}
			if in.RealityShort != "" {
				rs["shortIds"] = []string{in.RealityShort}
			}
			stream["security"] = "reality"
			stream["realitySettings"] = rs
		}
		mergeObject(stream, in.StreamJSON)

		entry := map[string]any{
			"tag":      in.Tag,
			"listen":   orDefault(in.Listen, "0.0.0.0"),
			"port":     in.Port,
			"protocol": in.Protocol,
			"settings": settings,
			"streamSettings": stream,
			"sniffing": map[string]any{
				"enabled":      in.Sniffing,
				"destOverride": []string{"http", "tls", "quic"},
				"routeOnly":    false,
			},
		}
		inJSON = append(inJSON, entry)
	}

	// outbounds
	var outJSON []any
	for i := range outbounds {
		o := &outbounds[i]
		if !o.Enabled {
			continue
		}
		settings := map[string]any{}
		mergeObject(settings, o.SettingsJSON)
		entry := map[string]any{"tag": o.Tag, "protocol": o.Protocol, "settings": settings}
		if strings.TrimSpace(o.StreamJSON) != "" {
			stream := map[string]any{}
			mergeObject(stream, o.StreamJSON)
			entry["streamSettings"] = stream
		}
		outJSON = append(outJSON, entry)
	}
	outJSON = append(outJSON,
		map[string]any{"tag": "direct", "protocol": "freedom", "settings": map[string]any{}},
		map[string]any{"tag": "blocked", "protocol": "blackhole", "settings": map[string]any{}})

	// routing rules
	var ruleJSON []any
	for i := range rules {
		r := &rules[i]
		if !r.Enabled {
			continue
		}
		rule := map[string]any{"outboundTag": r.OutboundTag}
		appendJSONArray(rule, "domain", r.DomainsJSON)
		appendJSONArray(rule, "ip", r.IPsJSON)
		appendJSONArray(rule, "protocol", r.ProtocolJSON)
		if r.InboundTag != "" {
			rule["inboundTag"] = []string{r.InboundTag}
		}
		if r.Port != "" {
			rule["port"] = r.Port
		}
		if r.Network != "" {
			rule["network"] = r.Network
		}
		ruleJSON = append(ruleJSON, rule)
	}
	// API rule must come first: traffic to the API port never leaves the machine
	ruleJSON = append([]any{map[string]any{"inboundTag": []string{"api"}, "outboundTag": "api"}}, ruleJSON...)

	cfg := map[string]any{
		"log":   map[string]any{"loglevel": orDefault(logLevel, "warning")},
		"stats": map[string]any{},
		"api":   map[string]any{"tag": "api", "services": []string{"StatsService"}},
		"policy": map[string]any{
			"levels": map[string]any{"0": map[string]any{"statsUserUplink": true, "statsUserDownlink": true}},
			"system": map[string]any{"statsInboundUplink": true, "statsInboundDownlink": true},
		},
		"inbounds":  append(inJSON, map[string]any{
			"listen":   "127.0.0.1",
			"port":     apiPort,
			"protocol": "dokodemo-door",
			"settings": map[string]any{"address": "127.0.0.1"},
			"tag":      "api",
		}),
		"outbounds": outJSON,
		"routing":   map[string]any{"domainStrategy": "IPIfNonMatch", "rules": ruleJSON},
	}

	buf, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return nil, problems, err
	}
	return buf, problems, nil
}

func appendJSONArray(rule map[string]any, key, raw string) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "[]" {
		return
	}
	var arr []any
	if json.Unmarshal([]byte(trimmed), &arr) == nil && len(arr) > 0 {
		rule[key] = arr
	}
}

func orDefault(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

// FormatPort is a helper used by share links.
func FormatPort(p int) string { return strconv.Itoa(p) }
