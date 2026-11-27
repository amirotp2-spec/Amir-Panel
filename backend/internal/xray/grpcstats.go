package xray

import (
	"context"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
)

// The Xray stats API is a gRPC service (xray.app.stats.command.StatsService).
// We talk to it with grpc-go but marshal the two tiny protobuf messages
// ourselves, avoiding a protoc/protobuf dependency.

// Stat is one counter returned by QueryStats.
type Stat struct {
	Name  string
	Value int64
}

// StatsRequest mirrors xray.app.stats.command.StatsRequest.
type StatsRequest struct {
	Pattern string
	Reset   bool
}

// Marshal encodes the protobuf wire format: field 1 = pattern (string),
// field 2 = reset (bool).
func (r *StatsRequest) Marshal() ([]byte, error) {
	var out []byte
	if r.Pattern != "" {
		out = appendVarintField(out, 1, 2)
		out = append(out, encodeVarint(uint64(len(r.Pattern)))...)
		out = append(out, r.Pattern...)
	}
	if r.Reset {
		out = append(out, 0x10, 0x01)
	}
	return out, nil
}

// StatsResponse mirrors xray.app.stats.command.StatsResponse (repeated Stat, field 1).
type StatsResponse struct {
	Stat []Stat
}

// Unmarshal decodes the protobuf wire format of StatsResponse.
func (r *StatsResponse) Unmarshal(data []byte) error {
	r.Stat = r.Stat[:0]
	i := 0
	for i < len(data) {
		tag, n := consumeVarint(data[i:])
		if n <= 0 {
			return errors.New("malformed protobuf tag")
		}
		i += n
		fieldNum := tag >> 3
		wireType := tag & 0x7
		switch {
		case fieldNum == 1 && wireType == 2: // repeated Stat
			length, n := consumeVarint(data[i:])
			if n <= 0 || i+int(n)+int(length) > len(data) {
				return errors.New("malformed protobuf length")
			}
			i += int(n)
			var s Stat
			if err := decodeStat(data[i:i+int(length)], &s); err != nil {
				return err
			}
			r.Stat = append(r.Stat, s)
			i += int(length)
		default:
			return fmt.Errorf("unsupported field %d wire type %d", fieldNum, wireType)
		}
	}
	return nil
}

func decodeStat(data []byte, s *Stat) error {
	i := 0
	for i < len(data) {
		tag, n := consumeVarint(data[i:])
		if n <= 0 {
			return errors.New("malformed protobuf tag")
		}
		i += n
		fieldNum := tag >> 3
		wireType := tag & 0x7
		switch {
		case fieldNum == 1 && wireType == 2: // name
			length, n := consumeVarint(data[i:])
			if n <= 0 || i+int(n)+int(length) > len(data) {
				return errors.New("malformed protobuf length")
			}
			i += int(n)
			s.Name = string(data[i : i+int(length)])
			i += int(length)
		case fieldNum == 2 && wireType == 0: // value int64
			v, n := consumeVarint(data[i:])
			if n <= 0 {
				return errors.New("malformed varint")
			}
			s.Value = int64(v)
			i += int(n)
		default:
			return fmt.Errorf("unsupported field %d wire type %d", fieldNum, wireType)
		}
	}
	return nil
}

func appendVarintField(out []byte, field, wire uint64) []byte {
	return append(out, encodeVarint(field<<3|wire)...)
}

func encodeVarint(v uint64) []byte {
	var buf [binary.MaxVarintLen64]byte
	n := binary.PutUvarint(buf[:], v)
	return buf[:n]
}

func consumeVarint(b []byte) (uint64, int) {
	v, n := binary.Uvarint(b)
	if n <= 0 {
		return 0, -1
	}
	return v, n
}

// protoCodec is a minimal grpc codec for the hand-marshaled messages.
type protoCodec struct{}

func (protoCodec) Marshal(v any) ([]byte, error) {
	switch m := v.(type) {
	case *StatsRequest:
		return m.Marshal()
	default:
		return nil, fmt.Errorf("cannot marshal %T", v)
	}
}

func (protoCodec) Unmarshal(data []byte, v any) error {
	switch m := v.(type) {
	case *StatsResponse:
		return m.Unmarshal(data)
	default:
		return fmt.Errorf("cannot unmarshal into %T", v)
	}
}

func (protoCodec) Name() string { return "proto" }

// StatsClient queries a Xray stats API endpoint.
type StatsClient struct {
	Addr   string // host:port of the Xray gRPC API
	Secure bool   // use TLS (self-signed allowed; only for explicitly configured nodes)
}

// NewStatsClient builds a client for addr.
func NewStatsClient(addr string, secure bool) *StatsClient {
	return &StatsClient{Addr: addr, Secure: secure}
}

// QueryStats fetches all counters, optionally resetting them server-side.
func (c *StatsClient) QueryStats(ctx context.Context, reset bool) ([]Stat, error) {
	var creds credentials.TransportCredentials
	if c.Secure {
		creds = credentials.NewTLS(&tls.Config{InsecureSkipVerify: true})
	} else {
		creds = insecure.NewCredentials()
	}
	dialCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	conn, err := grpc.NewClient(c.Addr, grpc.WithTransportCredentials(creds))
	if err != nil {
		return nil, fmt.Errorf("grpc client: %w", err)
	}
	defer conn.Close()

	req := &StatsRequest{Pattern: "", Reset: reset}
	resp := &StatsResponse{}
	callCtx, callCancel := context.WithTimeout(dialCtx, 6*time.Second)
	defer callCancel()
	err = conn.Invoke(callCtx, "/xray.app.stats.command.StatsService/QueryStats", req, resp, grpc.ForceCodec(protoCodec{}))
	if err != nil {
		return nil, fmt.Errorf("stats query: %w", err)
	}
	return resp.Stat, nil
}

// Probe checks whether the stats API answers; returns round-trip latency.
func (c *StatsClient) Probe(ctx context.Context) (int64, error) {
	start := time.Now()
	_, err := c.QueryStats(ctx, false)
	if err != nil {
		return 0, err
	}
	return time.Since(start).Milliseconds(), nil
}

// ParseUserStats extracts per-user uplink/downlink deltas keyed by email.
// Counter names look like: user>>>EMAIL>>>traffic>>>uplink|downlink
func ParseUserStats(stats []Stat) map[string][2]int64 {
	out := make(map[string][2]int64)
	for _, s := range stats {
		var email, dir string
		if strings2(s.Name, "user>>>") {
			parts := splitCounter(s.Name)
			if len(parts) >= 4 && parts[0] == "user" && parts[2] == "traffic" {
				email = parts[1]
				dir = parts[3]
			}
		}
		if email == "" || (dir != "uplink" && dir != "downlink") {
			continue
		}
		if s.Value < 0 || s.Value > math.MaxInt64/2 {
			continue
		}
		v := out[email]
		if dir == "uplink" {
			v[0] += s.Value
		} else {
			v[1] += s.Value
		}
		out[email] = v
	}
	return out
}

// simple replacements to avoid importing strings twice in hot paths
func strings2(s, prefix string) bool { return len(s) >= len(prefix) && s[:len(prefix)] == prefix }

func splitCounter(name string) []string {
	var parts []string
	start := 0
	for i := 0; i+len(">>>") <= len(name); i++ {
		if name[i:i+3] == ">>>" {
			parts = append(parts, name[start:i])
			start = i + 3
			i += 2
		}
	}
	parts = append(parts, name[start:])
	return parts
}
