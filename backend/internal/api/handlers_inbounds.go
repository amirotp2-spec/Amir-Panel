package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"amirpanel/internal/audit"
	"amirpanel/internal/auth"
	"amirpanel/internal/models"
	"amirpanel/internal/xray"
)

// --- inbounds ------------------------------------------------------------

func (s *Server) handleListInbounds(w http.ResponseWriter, r *http.Request) {
	list, err := s.Store.ListInbounds(r.Context(), QueryInt64(r, "node_id"))
	if err != nil {
		Err(w, 500, "failed to list inbounds")
		return
	}
	if list == nil {
		list = []models.Inbound{}
	}
	JSON(w, 200, list)
}

func (s *Server) handleGetInbound(w http.ResponseWriter, r *http.Request) {
	in, err := s.Store.GetInbound(r.Context(), PathID(r))
	if err != nil {
		Err(w, 404, "inbound not found")
		return
	}
	JSON(w, 200, in)
}

func (s *Server) handleCreateInbound(w http.ResponseWriter, r *http.Request) {
	var in models.Inbound
	if err := Decode(r, &in); err != nil {
		Err(w, 400, err.Error())
		return
	}
	in.Tag = strings.TrimSpace(in.Tag)
	if errs := xray.ValidateInbound(&in); len(errs) > 0 {
		Errf(w, 400, "%s", strings.Join(errs, "; "))
		return
	}
	node, err := s.Store.GetNode(r.Context(), in.NodeID)
	if err != nil {
		Err(w, 400, "node does not exist")
		return
	}
	_ = node
	in.SettingsJSON = normalizeJSONObj(in.SettingsJSON)
	in.StreamJSON = normalizeJSONObj(in.StreamJSON)
	id, err := s.Store.CreateInbound(r.Context(), &in)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			Err(w, 409, "an inbound with this tag or port already exists on the node")
			return
		}
		Err(w, 500, "failed to create inbound")
		return
	}
	audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionInboundCreate,
		"inbound/"+itoa(id), "created inbound "+in.Tag+" ("+in.Protocol+")", auth.ClientIP(r))
	created, _ := s.Store.GetInbound(r.Context(), id)
	JSON(w, 201, created)
}

func (s *Server) handleUpdateInbound(w http.ResponseWriter, r *http.Request) {
	id := PathID(r)
	existing, err := s.Store.GetInbound(r.Context(), id)
	if err != nil {
		Err(w, 404, "inbound not found")
		return
	}
	var in models.Inbound
	if err := Decode(r, &in); err != nil {
		Err(w, 400, err.Error())
		return
	}
	in.ID = existing.ID
	in.NodeID = existing.NodeID
	in.Tag = strings.TrimSpace(in.Tag)
	if errs := xray.ValidateInbound(&in); len(errs) > 0 {
		Errf(w, 400, "%s", strings.Join(errs, "; "))
		return
	}
	in.SettingsJSON = normalizeJSONObj(in.SettingsJSON)
	in.StreamJSON = normalizeJSONObj(in.StreamJSON)
	if err := s.Store.UpdateInbound(r.Context(), &in); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			Err(w, 409, "an inbound with this tag or port already exists on the node")
			return
		}
		Err(w, 500, "failed to update inbound")
		return
	}
	audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionInboundUpdate,
		"inbound/"+itoa(id), "updated inbound "+in.Tag, auth.ClientIP(r))
	updated, _ := s.Store.GetInbound(r.Context(), id)
	JSON(w, 200, updated)
}

func (s *Server) handleDeleteInbound(w http.ResponseWriter, r *http.Request) {
	id := PathID(r)
	in, err := s.Store.GetInbound(r.Context(), id)
	if err != nil {
		Err(w, 404, "inbound not found")
		return
	}
	if err := s.Store.DeleteInbound(r.Context(), id); err != nil {
		Err(w, 500, "failed to delete inbound")
		return
	}
	audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionInboundDelete,
		"inbound/"+itoa(id), "deleted inbound "+in.Tag, auth.ClientIP(r))
	JSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) inboundDuplicate(w http.ResponseWriter, r *http.Request) {
	in, err := s.Store.GetInbound(r.Context(), PathID(r))
	if err != nil {
		Err(w, 404, "inbound not found")
		return
	}
	in.ID = 0
	in.Name = in.Name + " copy"
	in.Tag = in.Tag + "-copy"
	in.Port = 0 // must be changed before save
	in.Enabled = false
	if in.Port == 0 {
		// find a free port on the node
		existing, _ := s.Store.ListInbounds(r.Context(), in.NodeID)
		used := map[int]bool{}
		for _, e := range existing {
			used[e.Port] = true
		}
		for p := in.Port + 1; p < 65535; p++ {
			if !used[p] && p != s.Cfg.XrayAPIPort {
				in.Port = p
				break
			}
		}
	}
	in.SettingsJSON = normalizeJSONObj(in.SettingsJSON)
	in.StreamJSON = normalizeJSONObj(in.StreamJSON)
	id, err := s.Store.CreateInbound(r.Context(), in)
	if err != nil {
		Err(w, 500, "failed to duplicate inbound (port conflict?)")
		return
	}
	audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionInboundCreate,
		"inbound/"+itoa(id), "duplicated inbound", auth.ClientIP(r))
	created, _ := s.Store.GetInbound(r.Context(), id)
	JSON(w, 201, created)
}

func (s *Server) inboundSetEnabled(enabled bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := PathID(r)
		if err := s.Store.SetInboundEnabled(r.Context(), id, enabled); err != nil {
			Err(w, 500, "failed to update inbound")
			return
		}
		verb := "enabled"
		if !enabled {
			verb = "disabled"
		}
		audit.Log(s.Store.DB, authAdminID(r), s.adminUsername(r), audit.ActionInboundUpdate,
			"inbound/"+itoa(id), verb, auth.ClientIP(r))
		JSON(w, 200, map[string]bool{"ok": true})
	}
}

// inboundValidate validates an inbound structurally and, when available,
// against the real xray binary in the context of the whole node config.
func (s *Server) inboundValidate(w http.ResponseWriter, r *http.Request) {
	in, err := s.Store.GetInbound(r.Context(), PathID(r))
	if err != nil {
		Err(w, 404, "inbound not found")
		return
	}
	node, _ := s.Store.GetNode(r.Context(), in.NodeID)
	buf, problems, err := s.renderNode(r.Context(), node)
	resp := map[string]any{"structural": problems}
	if err != nil {
		resp["render"] = []string{err.Error()}
	}
	if len(problems) == 0 && err == nil {
		ok, msg, _ := s.Xray.Validate(r.Context(), buf)
		resp["binary"] = ok
		resp["binary_message"] = msg
	}
	JSON(w, 200, resp)
}

func (s *Server) inboundApply(w http.ResponseWriter, r *http.Request) {
	in, err := s.Store.GetInbound(r.Context(), PathID(r))
	if err != nil {
		Err(w, 404, "inbound not found")
		return
	}
	node, err := s.Store.GetNode(r.Context(), in.NodeID)
	if err != nil {
		Err(w, 404, "node not found")
		return
	}
	if err := s.ApplyNodeConfig(r.Context(), node, s.adminUsername(r), auth.ClientIP(r)); err != nil {
		Err(w, 500, err.Error())
		return
	}
	JSON(w, 200, map[string]bool{"ok": true})
}

// inboundRealityKeypair generates a fresh X25519 keypair for Reality.
func (s *Server) inboundRealityKeypair(w http.ResponseWriter, r *http.Request) {
	pub, priv, err := xray.RealityKeypair()
	if err != nil {
		Err(w, 500, "failed to generate keypair")
		return
	}
	JSON(w, 200, map[string]string{"public_key": pub, "private_key": priv})
}

// normalizeJSONObj keeps JSON object fields normalized or "{}".
func normalizeJSONObj(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "{}"
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(trimmed), &obj); err != nil {
		return "{}" // invalid JSON was rejected by validation already
	}
	out, err := json.Marshal(obj)
	if err != nil {
		return "{}"
	}
	return string(out)
}
