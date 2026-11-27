package api

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"amirpanel/internal/audit"
	"amirpanel/internal/auth"
	"amirpanel/internal/models"
	"amirpanel/internal/store"
	"amirpanel/internal/xray"
)

// --- clients ---------------------------------------------------------------

func (s *Server) handleListClients(w http.ResponseWriter, r *http.Request) {
	f := store.ClientFilter{
		NodeID:    QueryInt64(r, "node_id"),
		InboundID: QueryInt64(r, "inbound_id"),
		Search:    QueryStr(r, "search"),
	}
	list, err := s.Store.ListClients(r.Context(), f)
	if err != nil {
		Err(w, 500, "failed to list clients")
		return
	}
	if list == nil {
		list = []models.Client{}
	}
	JSON(w, 200, list)
}

func (s *Server) handleGetClient(w http.ResponseWriter, r *http.Request) {
	c, err := s.Store.GetClient(r.Context(), PathID(r))
	if err != nil {
		Err(w, 404, "client not found")
		return
	}
	JSON(w, 200, c)
}

func (s *Server) handleCreateClient(w http.ResponseWriter, r *http.Request) {
	var c models.Client
	if err := Decode(r, &c); err != nil {
		Err(w, 400, err.Error())
		return
	}
	in, err := s.Store.GetInbound(r.Context(), c.InboundID)
	if err != nil {
		Err(w, 400, "inbound does not exist")
		return
	}
	if strings.TrimSpace(c.UUID) == "" {
		u, err := xray.NewUUID()
		if err != nil {
			Err(w, 500, "failed to generate UUID")
			return
		}
		c.UUID = u
	}
	c.Email = strings.TrimSpace(c.Email)
	c.Name = strings.TrimSpace(c.Name)
	if errs := xray.ValidateClient(&c, in); len(errs) > 0 {
		Errf(w, 400, "%s", strings.Join(errs, "; "))
		return
	}
	if taken, _ := s.Store.EmailInUse(r.Context(), c.Email, 0); taken {
		Err(w, 409, "this email (user id) is already used by another client")
		return
	}
	if c.ExpiresAt != nil {
		if c.ExpiresAt.Before(time.Now()) {
			Err(w, 400, "expiration date is in the past")
			return
		}
		utc := c.ExpiresAt.UTC()
		c.ExpiresAt = &utc
	}
	id, err := s.Store.CreateClient(r.Context(), &c)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			Err(w, 409, "this email (user id) is already used by another client")
			return
		}
		Err(w, 500, "failed to create client")
		return
	}
	// create the subscription token immediately
	if _, err := s.Store.EnsureSubscription(r.Context(), id); err != nil {
		// not fatal; can be created later from Subscriptions page
		_ = err
	}
	audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionClientCreate,
		"client/"+itoa(id), "created client "+c.Email, auth.ClientIP(r))
	created, _ := s.Store.GetClient(r.Context(), id)
	JSON(w, 201, created)
}

func (s *Server) handleUpdateClient(w http.ResponseWriter, r *http.Request) {
	id := PathID(r)
	existing, err := s.Store.GetClient(r.Context(), id)
	if err != nil {
		Err(w, 404, "client not found")
		return
	}
	var c models.Client
	if err := Decode(r, &c); err != nil {
		Err(w, 400, err.Error())
		return
	}
	c.ID = existing.ID
	c.Email = strings.TrimSpace(c.Email)
	c.Name = strings.TrimSpace(c.Name)
	in, err := s.Store.GetInbound(r.Context(), c.InboundID)
	if err != nil {
		Err(w, 400, "inbound does not exist")
		return
	}
	if errs := xray.ValidateClient(&c, in); len(errs) > 0 {
		Errf(w, 400, "%s", strings.Join(errs, "; "))
		return
	}
	if taken, _ := s.Store.EmailInUse(r.Context(), c.Email, id); taken {
		Err(w, 409, "this email (user id) is already used by another client")
		return
	}
	if c.ExpiresAt != nil {
		utc := c.ExpiresAt.UTC()
		c.ExpiresAt = &utc
	}
	if err := s.Store.UpdateClient(r.Context(), &c); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			Err(w, 409, "this email (user id) is already used by another client")
			return
		}
		Err(w, 500, "failed to update client")
		return
	}
	audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionClientUpdate,
		"client/"+itoa(id), "updated client "+c.Email, auth.ClientIP(r))
	updated, _ := s.Store.GetClient(r.Context(), id)
	JSON(w, 200, updated)
}

func (s *Server) handleDeleteClient(w http.ResponseWriter, r *http.Request) {
	id := PathID(r)
	c, err := s.Store.GetClient(r.Context(), id)
	if err != nil {
		Err(w, 404, "client not found")
		return
	}
	if err := s.Store.DeleteClient(r.Context(), id); err != nil {
		Err(w, 500, "failed to delete client")
		return
	}
	audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionClientDelete,
		"client/"+itoa(id), "deleted client "+c.Email, auth.ClientIP(r))
	JSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) clientSetEnabled(enabled bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := PathID(r)
		if err := s.Store.SetClientEnabled(r.Context(), id, enabled); err != nil {
			Err(w, 500, "failed to update client")
			return
		}
		verb := "enabled"
		if !enabled {
			verb = "disabled"
		}
		audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionClientUpdate,
			"client/"+itoa(id), verb, auth.ClientIP(r))
		JSON(w, 200, map[string]bool{"ok": true})
	}
}

func (s *Server) clientResetTraffic(w http.ResponseWriter, r *http.Request) {
	id := PathID(r)
	if err := s.Store.ResetTraffic(r.Context(), id); err != nil {
		Err(w, 500, "failed to reset traffic")
		return
	}
	audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionClientUpdate,
		"client/"+itoa(id), "traffic reset", auth.ClientIP(r))
	JSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) clientExtend(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Days int `json:"days"`
	}
	if err := Decode(r, &req); err != nil {
		Err(w, 400, err.Error())
		return
	}
	if req.Days <= 0 || req.Days > 3650 {
		Err(w, 400, "days must be between 1 and 3650")
		return
	}
	id := PathID(r)
	if err := s.Store.ExtendClientExpiration(r.Context(), id, req.Days); err != nil {
		Err(w, 500, "failed to extend expiration")
		return
	}
	audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionClientUpdate,
		"client/"+itoa(id), fmt.Sprintf("expiration extended by %d days", req.Days), auth.ClientIP(r))
	updated, _ := s.Store.GetClient(r.Context(), id)
	JSON(w, 200, updated)
}

func (s *Server) clientRegenerateSub(w http.ResponseWriter, r *http.Request) {
	id := PathID(r)
	// find or create the subscription then rotate it
	sub, err := s.Store.EnsureSubscription(r.Context(), id)
	if err != nil {
		Err(w, 500, "failed to load subscription")
		return
	}
	newSub, err := s.Store.RotateSubscription(r.Context(), sub.ID)
	if err != nil {
		Err(w, 500, "failed to rotate subscription token")
		return
	}
	audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionSubRotate,
		"subscription/"+itoa(sub.ID), "token rotated for client/"+itoa(id), auth.ClientIP(r))
	JSON(w, 200, newSub)
}

func (s *Server) clientSubscriptionInfo(w http.ResponseWriter, r *http.Request) {
	id := PathID(r)
	sub, err := s.Store.EnsureSubscription(r.Context(), id)
	if err != nil {
		Err(w, 500, "failed to load subscription")
		return
	}
	base := s.subscriptionBaseURL(r)
	url := fmt.Sprintf("%s/sub/%s", base, sub.Token)
	JSON(w, 200, map[string]any{"id": sub.ID, "token": sub.Token, "url": url,
		"revoked": sub.Revoked, "created_at": sub.CreatedAt})
}

// clientConfig builds the real share configuration for a client.
func (s *Server) clientConfig(w http.ResponseWriter, r *http.Request) {
	c, err := s.Store.GetClient(r.Context(), PathID(r))
	if err != nil {
		Err(w, 404, "client not found")
		return
	}
	in, err := s.Store.GetInbound(r.Context(), c.InboundID)
	if err != nil {
		Err(w, 500, "client inbound not found")
		return
	}
	node, err := s.Store.GetNode(r.Context(), in.NodeID)
	if err != nil {
		Err(w, 500, "client node not found")
		return
	}
	if !node.Enabled {
		JSON(w, 409, map[string]string{"error": "the node of this client is disabled"})
		return
	}
	uri, err := xray.BuildShareLink(node, in, c)
	if err != nil {
		Err(w, 500, err.Error())
		return
	}
	resp := map[string]any{
		"protocol":   in.Protocol,
		"uri":        uri,
		"node":       node.Name,
		"node_id":    node.ID,
		"inbound":    in.Name,
		"inbound_id": in.ID,
		"address":    xray.HostFor(node),
		"port":       in.Port,
		"network":    in.Network,
		"security":   in.Security,
		"uuid":       c.UUID,
		"email":      c.Email,
	}
	if in.Protocol == "vmess" {
		resp["vmess_json"] = xray.VMessJSON(node, in, c)
	}
	JSON(w, 200, resp)
}
