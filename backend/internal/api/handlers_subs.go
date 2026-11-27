package api

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
	"time"

	"amirpanel/internal/models"
	"amirpanel/internal/xray"
)

// handlePublicSub serves the subscription endpoint. No authentication: the
// token IS the credential. Responses are generated live from the database
// and the current inbound/node configuration.
func (s *Server) handlePublicSub(rawFormat bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.PathValue("token")
		if token == "" || len(token) < 16 {
			Err(w, http.StatusNotFound, "invalid subscription token")
			return
		}
		var subID, clientID int64
		var revoked bool
		err := s.Store.DB.QueryRow(r.Context(),
			`SELECT id, client_id, revoked FROM subscriptions WHERE token = ?`, token).
			Scan(&subID, &clientID, &revoked)
		if err != nil || revoked {
			Err(w, http.StatusNotFound, "invalid or revoked subscription token")
			return
		}
		client, err := s.Store.GetClient(r.Context(), clientID)
		if err != nil {
			Err(w, http.StatusNotFound, "client for this subscription no longer exists")
			return
		}
		if !client.Enabled {
			s.subReject(w, client, "subscription disabled by administrator")
			return
		}
		if client.ExpiresAt != nil && client.ExpiresAt.Before(time.Now()) {
			s.subReject(w, client, "subscription expired")
			return
		}
		if client.TrafficLimit > 0 && client.UsedUp+client.UsedDown >= client.TrafficLimit {
			s.subReject(w, client, "traffic limit reached")
			return
		}
		in, err := s.Store.GetInbound(r.Context(), client.InboundID)
		if err != nil || !in.Enabled {
			Err(w, http.StatusServiceUnavailable, "the inbound of this subscription is currently unavailable")
			return
		}
		node, err := s.Store.GetNode(r.Context(), in.NodeID)
		if err != nil || !node.Enabled {
			Err(w, http.StatusServiceUnavailable, "the node of this subscription is currently unavailable")
			return
		}
		uri, err := xray.BuildShareLink(node, in, client)
		if err != nil {
			Err(w, http.StatusInternalServerError, "failed to build configuration")
			return
		}
		links := []string{uri}
		body := strings.Join(links, "\n")
		if !rawFormat {
			body = base64.StdEncoding.EncodeToString([]byte(body))
		}
		// standard subscription headers consumed by common clients
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Profile-Update-Interval", "24")
		total := client.TrafficLimit
		expire := int64(0)
		if client.ExpiresAt != nil {
			expire = client.ExpiresAt.Unix()
		}
		w.Header().Set("Subscription-Userinfo", fmt.Sprintf(
			"upload=%d; download=%d; total=%d; expire=%d",
			client.UsedUp, client.UsedDown, total, expire))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(body))
	}
}

func (s *Server) subReject(w http.ResponseWriter, c *models.Client, reason string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusForbidden)
	_, _ = w.Write([]byte(reason + "\n"))
}

// subscriptionBaseURL resolves the public base URL for subscription links.
func (s *Server) subscriptionBaseURL(r *http.Request) string {
	settings, _ := s.Store.AllSettings(r.Context())
	if base := strings.TrimRight(settings["subscription_base_url"], "/"); base != "" {
		return base
	}
	scheme := "http"
	if proto := r.Header.Get("X-Forwarded-Proto"); proto == "https" {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

func (s *Server) handleListSubs(w http.ResponseWriter, r *http.Request) {
	list, err := s.Store.ListSubscriptions(r.Context())
	if err != nil {
		Err(w, 500, "failed to list subscriptions")
		return
	}
	if list == nil {
		list = []map[string]any{}
	}
	base := s.subscriptionBaseURL(r)
	for _, m := range list {
		if token, ok := m["token"].(string); ok {
			m["url"] = base + "/sub/" + token
		}
	}
	JSON(w, 200, list)
}

func (s *Server) subRotate(w http.ResponseWriter, r *http.Request) {
	sub, err := s.Store.RotateSubscription(r.Context(), PathID(r))
	if err != nil {
		Err(w, 404, "subscription not found")
		return
	}
	auditLogRotate(s, r, sub.ClientID)
	base := s.subscriptionBaseURL(r)
	JSON(w, 200, map[string]any{"id": sub.ID, "token": sub.Token, "url": base + "/sub/" + sub.Token})
}

func (s *Server) subRevoke(w http.ResponseWriter, r *http.Request) {
	if err := s.Store.RevokeSubscription(r.Context(), PathID(r)); err != nil {
		Err(w, 500, "failed to revoke subscription")
		return
	}
	auditLogRevoke(s, r)
	JSON(w, 200, map[string]bool{"ok": true})
}
