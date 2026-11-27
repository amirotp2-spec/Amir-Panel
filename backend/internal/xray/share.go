package xray

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"golang.org/x/crypto/curve25519"

	"amirpanel/internal/models"
)

// NewUUID returns a random RFC 4122 v4 UUID.
func NewUUID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// RealityKeypair generates an X25519 keypair in Xray's base64 format
// (URL-safe, unpadded — matching `xray x25519` output).
func RealityKeypair() (publicKey, privateKey string, err error) {
	priv := make([]byte, 32)
	if _, err = rand.Read(priv); err != nil {
		return
	}
	priv[0] &= 248
	priv[31] &= 127
	priv[31] |= 64
	pub, err := curve25519.X25519(priv, curve25519.Basepoint)
	if err != nil {
		return
	}
	return base64.RawURLEncoding.EncodeToString(pub),
		base64.RawURLEncoding.EncodeToString(priv), nil
}

// decodeKeyB64 accepts both URL-safe and standard unpadded base64.
func decodeKeyB64(s string) ([]byte, error) {
	if b, err := base64.RawURLEncoding.DecodeString(s); err == nil {
		return b, nil
	}
	return base64.RawStdEncoding.DecodeString(s)
}

// RealityPublicFromPrivate derives the public key for share links.
func RealityPublicFromPrivate(privB64 string) string {
	priv, err := decodeKeyB64(privB64)
	if err != nil || len(priv) != 32 {
		return ""
	}
	pub, err := curve25519.X25519(priv, curve25519.Basepoint)
	if err != nil {
		return ""
	}
	return base64.RawURLEncoding.EncodeToString(pub)
}

// ShareTarget describes what endpoint a share link points at.
type ShareTarget struct {
	Host string // public address of the node
	Port int
}

// HostFor resolves the public host of a node.
func HostFor(node *models.Node) string {
	if node.PublicAddr != "" {
		return node.PublicAddr
	}
	return node.Address
}

// BuildShareLink generates the client share URI (VLESS/VMess/Trojan)
// corresponding to the actual node, inbound and client rows.
func BuildShareLink(node *models.Node, in *models.Inbound, c *models.Client) (string, error) {
	host := HostFor(node)
	if host == "" {
		return "", fmt.Errorf("node has no address configured")
	}
	frag := c.Name
	if frag == "" {
		frag = c.Email
	}

	switch in.Protocol {
	case "vless":
		return buildVLESS(host, in, c, frag), nil
	case "vmess":
		return buildVMESS(host, in, c, frag), nil
	case "trojan":
		return buildTrojan(host, in, c, frag), nil
	default:
		return "", fmt.Errorf("unsupported protocol %q for share link", in.Protocol)
	}
}

func commonTransportParams(in *models.Inbound, q url.Values) {
	switch in.Network {
	case "ws":
		q.Set("type", "ws")
		if in.Path != "" {
			q.Set("path", in.Path)
		}
		if in.HostHeader != "" {
			q.Set("host", in.HostHeader)
		}
	case "grpc":
		q.Set("type", "grpc")
		if in.ServiceName != "" {
			q.Set("serviceName", in.ServiceName)
		}
		q.Set("mode", "gun")
	case "http":
		q.Set("type", "http")
		if in.Path != "" {
			q.Set("path", in.Path)
		}
		if in.HostHeader != "" {
			q.Set("host", in.HostHeader)
		}
	case "httpupgrade":
		q.Set("type", "httpupgrade")
		if in.Path != "" {
			q.Set("path", in.Path)
		}
		if in.HostHeader != "" {
			q.Set("host", in.HostHeader)
		}
	case "kcp":
		q.Set("type", "kcp")
		if in.Path != "" {
			q.Set("seed", in.Path)
		}
		q.Set("headerType", "none")
	default:
		q.Set("type", "tcp")
		q.Set("headerType", "none")
	}
}

func securityParams(in *models.Inbound, q url.Values) {
	switch in.Security {
	case "tls":
		q.Set("security", "tls")
		if in.SNI != "" {
			q.Set("sni", in.SNI)
		}
		q.Set("fp", "chrome")
	case "reality":
		q.Set("security", "reality")
		if in.SNI != "" {
			q.Set("sni", in.SNI)
		}
		q.Set("fp", "chrome")
		if pub := RealityPublicFromPrivate(in.RealityPriv); pub != "" {
			q.Set("pbk", pub)
		}
		if in.RealityShort != "" {
			q.Set("sid", in.RealityShort)
		}
		q.Set("spx", "/")
	default:
		q.Set("security", "none")
	}
}

func buildVLESS(host string, in *models.Inbound, c *models.Client, frag string) string {
	q := url.Values{}
	q.Set("encryption", "none")
	if c.Flow != "" {
		q.Set("flow", c.Flow)
	}
	commonTransportParams(in, q)
	securityParams(in, q)
	u := url.URL{
		Scheme:   "vless",
		User:     url.User(c.UUID),
		Host:     fmt.Sprintf("%s:%d", host, in.Port),
		RawQuery: q.Encode(),
		Fragment: frag,
	}
	return u.String()
}

func buildTrojan(host string, in *models.Inbound, c *models.Client, frag string) string {
	q := url.Values{}
	commonTransportParams(in, q)
	securityParams(in, q)
	u := url.URL{
		Scheme:   "trojan",
		User:     url.User(c.UUID), // trojan password = uuid
		Host:     fmt.Sprintf("%s:%d", host, in.Port),
		RawQuery: q.Encode(),
		Fragment: frag,
	}
	return u.String()
}

func buildVMESS(host string, in *models.Inbound, c *models.Client, frag string) string {
	tls := ""
	switch in.Security {
	case "tls", "reality":
		tls = "tls"
	}
	m := map[string]any{
		"v":    "2",
		"ps":   frag,
		"add":  host,
		"port": fmt.Sprintf("%d", in.Port),
		"id":   c.UUID,
		"aid":  "0",
		"scy":  "auto",
		"net":  in.Network,
		"type": "none",
		"host": in.HostHeader,
		"path": in.Path,
		"tls":  tls,
		"sni":  in.SNI,
		"fp":   "chrome",
	}
	if in.Network == "grpc" {
		m["path"] = in.ServiceName
	}
	raw, _ := json.Marshal(m)
	return "vmess://" + base64.StdEncoding.EncodeToString(raw)
}

// VMessJSON returns the pretty JSON of the VMess share object (Configurations page).
func VMessJSON(node *models.Node, in *models.Inbound, c *models.Client) string {
	link, err := BuildShareLink(node, in, c)
	if err != nil || !strings.HasPrefix(link, "vmess://") {
		return ""
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(link, "vmess://"))
	if err != nil {
		return ""
	}
	var pretty bytes.Buffer
	if json.Indent(&pretty, raw, "", "  ") != nil {
		return string(raw)
	}
	return pretty.String()
}
