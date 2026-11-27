package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"amirpanel/internal/audit"
	"amirpanel/internal/auth"
	"amirpanel/internal/models"
	"amirpanel/internal/xray"
)

// --- routing rules ---------------------------------------------------------

func (s *Server) handleListRules(w http.ResponseWriter, r *http.Request) {
	list, err := s.Store.ListRules(r.Context(), QueryInt64(r, "node_id"))
	if err != nil {
		Err(w, 500, "failed to list routing rules")
		return
	}
	if list == nil {
		list = []models.RoutingRule{}
	}
	JSON(w, 200, list)
}

func (s *Server) ruleFromBody(r *http.Request, w http.ResponseWriter, existing *models.RoutingRule) (*models.RoutingRule, bool) {
	var rule models.RoutingRule
	if err := Decode(r, &rule); err != nil {
		Err(w, 400, err.Error())
		return nil, false
	}
	// normalize arrays to compact JSON
	for name, raw := range map[string]*string{
		"domains": &rule.DomainsJSON, "ips": &rule.IPsJSON, "protocol": &rule.ProtocolJSON,
	} {
		trimmed := strings.TrimSpace(*raw)
		if trimmed == "" {
			*raw = "[]"
			continue
		}
		var arr []any
		if err := json.Unmarshal([]byte(trimmed), &arr); err != nil {
			Errf(w, 400, "%s must be a JSON array", name)
			return nil, false
		}
		out, _ := json.Marshal(arr)
		*raw = string(out)
	}
	return &rule, true
}

func (s *Server) validateRuleOr400(w http.ResponseWriter, r *http.Request, rule *models.RoutingRule) bool {
	known, err := s.outboundTags(r.Context(), rule.NodeID)
	if err != nil {
		Err(w, 500, "failed to load outbounds")
		return false
	}
	known["direct"] = true
	known["blocked"] = true
	known["api"] = true
	if errs := xray.ValidateRule(rule, known); len(errs) > 0 {
		Errf(w, 400, "%s", strings.Join(errs, "; "))
		return false
	}
	return true
}

// outboundTags returns the enabled outbound tags of a node.
func (s *Server) outboundTags(ctx context.Context, nodeID int64) (map[string]bool, error) {
	obs, err := s.Store.ListOutbounds(ctx, nodeID)
	if err != nil {
		return nil, err
	}
	tags := map[string]bool{}
	for _, o := range obs {
		if o.Enabled {
			tags[o.Tag] = true
		}
	}
	return tags, nil
}

func (s *Server) handleCreateRule(w http.ResponseWriter, r *http.Request) {
	rule, ok := s.ruleFromBody(r, w, nil)
	if !ok {
		return
	}
	if !s.validateRuleOr400(w, r, rule) {
		return
	}
	id, err := s.Store.CreateRule(r.Context(), rule)
	if err != nil {
		Err(w, 500, "failed to create routing rule")
		return
	}
	audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionRoutingSave,
		"rule/"+itoa(id), "created routing rule → "+rule.OutboundTag, auth.ClientIP(r))
	created, _ := s.Store.GetRule(r.Context(), id)
	JSON(w, 201, created)
}

func (s *Server) handleUpdateRule(w http.ResponseWriter, r *http.Request) {
	id := PathID(r)
	existing, err := s.Store.GetRule(r.Context(), id)
	if err != nil {
		Err(w, 404, "rule not found")
		return
	}
	rule, ok := s.ruleFromBody(r, w, existing)
	if !ok {
		return
	}
	rule.ID = existing.ID
	rule.NodeID = existing.NodeID
	if !s.validateRuleOr400(w, r, rule) {
		return
	}
	if err := s.Store.UpdateRule(r.Context(), rule); err != nil {
		Err(w, 500, "failed to update routing rule")
		return
	}
	audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionRoutingSave,
		"rule/"+itoa(id), "updated routing rule", auth.ClientIP(r))
	updated, _ := s.Store.GetRule(r.Context(), id)
	JSON(w, 200, updated)
}

func (s *Server) handleDeleteRule(w http.ResponseWriter, r *http.Request) {
	id := PathID(r)
	if err := s.Store.DeleteRule(r.Context(), id); err != nil {
		Err(w, 500, "failed to delete routing rule")
		return
	}
	audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionRoutingSave,
		"rule/"+itoa(id), "deleted routing rule", auth.ClientIP(r))
	JSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) ruleSetEnabled(enabled bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := PathID(r)
		rule, err := s.Store.GetRule(r.Context(), id)
		if err != nil {
			Err(w, 404, "rule not found")
			return
		}
		rule.Enabled = enabled
		if err := s.Store.UpdateRule(r.Context(), rule); err != nil {
			Err(w, 500, "failed to update routing rule")
			return
		}
		verb := "enabled"
		if !enabled {
			verb = "disabled"
		}
		audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionRoutingSave,
			"rule/"+itoa(id), verb, auth.ClientIP(r))
		JSON(w, 200, map[string]bool{"ok": true})
	}
}

// ruleValidate validates a single rule without persisting it.
func (s *Server) ruleValidate(w http.ResponseWriter, r *http.Request) {
	rule, ok := s.ruleFromBody(r, w, nil)
	if !ok {
		return
	}
	known, err := s.outboundTags(r.Context(), rule.NodeID)
	if err != nil {
		Err(w, 500, "failed to load outbounds")
		return
	}
	known["direct"] = true
	known["blocked"] = true
	known["api"] = true
	errs := xray.ValidateRule(rule, known)
	if errs == nil {
		errs = []string{}
	}
	JSON(w, 200, map[string]any{"problems": errs})
}

// --- outbounds -------------------------------------------------------------

func (s *Server) handleListOutbounds(w http.ResponseWriter, r *http.Request) {
	list, err := s.Store.ListOutbounds(r.Context(), QueryInt64(r, "node_id"))
	if err != nil {
		Err(w, 500, "failed to list outbounds")
		return
	}
	if list == nil {
		list = []models.Outbound{}
	}
	JSON(w, 200, list)
}

func (s *Server) handleCreateOutbound(w http.ResponseWriter, r *http.Request) {
	var o models.Outbound
	if err := Decode(r, &o); err != nil {
		Err(w, 400, err.Error())
		return
	}
	o.Tag = strings.TrimSpace(o.Tag)
	o.Protocol = strings.TrimSpace(o.Protocol)
	if errs := xray.ValidateOutbound(&o); len(errs) > 0 {
		Errf(w, 400, "%s", strings.Join(errs, "; "))
		return
	}
	o.SettingsJSON = normalizeJSONObj(o.SettingsJSON)
	o.StreamJSON = normalizeJSONObj(o.StreamJSON)
	id, err := s.Store.CreateOutbound(r.Context(), &o)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			Err(w, 409, "an outbound with this tag already exists on the node")
			return
		}
		Err(w, 500, "failed to create outbound")
		return
	}
	audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionOutboundSave,
		"outbound/"+itoa(id), "created outbound "+o.Tag, auth.ClientIP(r))
	created, _ := s.Store.GetOutbound(r.Context(), id)
	JSON(w, 201, created)
}

func (s *Server) handleUpdateOutbound(w http.ResponseWriter, r *http.Request) {
	id := PathID(r)
	existing, err := s.Store.GetOutbound(r.Context(), id)
	if err != nil {
		Err(w, 404, "outbound not found")
		return
	}
	var o models.Outbound
	if err := Decode(r, &o); err != nil {
		Err(w, 400, err.Error())
		return
	}
	o.ID = existing.ID
	o.NodeID = existing.NodeID
	o.Tag = strings.TrimSpace(o.Tag)
	if errs := xray.ValidateOutbound(&o); len(errs) > 0 {
		Errf(w, 400, "%s", strings.Join(errs, "; "))
		return
	}
	o.SettingsJSON = normalizeJSONObj(o.SettingsJSON)
	o.StreamJSON = normalizeJSONObj(o.StreamJSON)
	if err := s.Store.UpdateOutbound(r.Context(), &o); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			Err(w, 409, "an outbound with this tag already exists on the node")
			return
		}
		Err(w, 500, "failed to update outbound")
		return
	}
	audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionOutboundSave,
		"outbound/"+itoa(id), "updated outbound "+o.Tag, auth.ClientIP(r))
	updated, _ := s.Store.GetOutbound(r.Context(), id)
	JSON(w, 200, updated)
}

func (s *Server) handleDeleteOutbound(w http.ResponseWriter, r *http.Request) {
	id := PathID(r)
	o, err := s.Store.GetOutbound(r.Context(), id)
	if err != nil {
		Err(w, 404, "outbound not found")
		return
	}
	if err := s.Store.DeleteOutbound(r.Context(), id); err != nil {
		Err(w, 500, "failed to delete outbound")
		return
	}
	audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionOutboundSave,
		"outbound/"+itoa(id), "deleted outbound "+o.Tag, auth.ClientIP(r))
	JSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) outboundSetEnabled(enabled bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := PathID(r)
		o, err := s.Store.GetOutbound(r.Context(), id)
		if err != nil {
			Err(w, 404, "outbound not found")
			return
		}
		o.Enabled = enabled
		if err := s.Store.UpdateOutbound(r.Context(), o); err != nil {
			Err(w, 500, "failed to update outbound")
			return
		}
		verb := "enabled"
		if !enabled {
			verb = "disabled"
		}
		audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionOutboundSave,
			"outbound/"+itoa(id), verb, auth.ClientIP(r))
		JSON(w, 200, map[string]bool{"ok": true})
	}
}

// outboundValidate validates an outbound definition without saving.
func (s *Server) outboundValidate(w http.ResponseWriter, r *http.Request) {
	var o models.Outbound
	if err := Decode(r, &o); err != nil {
		Err(w, 400, err.Error())
		return
	}
	errs := xray.ValidateOutbound(&o)
	if errs == nil {
		errs = []string{}
	}
	JSON(w, 200, map[string]any{"problems": errs})
}
