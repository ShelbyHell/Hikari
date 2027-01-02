package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"mikan/internal/nodeapi"
	"mikan/internal/panel/store/db"
)

type tailscaleOutput struct {
	Body struct {
		UpstreamStatus
		Settings   *nodeapi.TailscaleOptions `json:"settings,omitempty"`
		HasAuthKey bool                      `json:"has_auth_key"`
	}
}

type putTailscaleInput struct {
	ID   int64 `path:"id" minimum:"1"`
	Body struct {
		nodeapi.TailscaleOptions
		AuthKey *string `json:"auth_key,omitempty" doc:"Новый ключ регистрации. Для сохранения текущей регистрации не передавайте поле."`
	}
}

func (h *handlers) registerTailscale() {
	const path = "/api/v1/nodes/{id}/tailscale"
	huma.Register(h.api, upstreamOperation("get-node-tailscale", http.MethodGet, path, "Настройки Tailscale ноды"), h.getTailscale)
	huma.Register(h.api, upstreamOperation("put-node-tailscale", http.MethodPut, path, "Настроить Tailscale ноды"), h.putTailscale)
	huma.Register(h.api, upstreamOperation("delete-node-tailscale", http.MethodDelete, path, "Удалить Tailscale ноды"), h.deleteTailscale)
}

func (h *handlers) getTailscale(ctx context.Context, in *nodeIDInput) (*tailscaleOutput, error) {
	var ts nodeapi.Tailscale
	v, err := h.upstreamStatus(ctx, in.ID, nodeapi.TailscaleKind, &ts)
	if err != nil {
		return nil, err
	}
	out := &tailscaleOutput{}
	out.Body.UpstreamStatus = v
	if v.Configured {
		out.Body.Settings = &ts.TailscaleOptions
		out.Body.HasAuthKey = ts.AuthKey != ""
	}
	return out, nil
}

func (h *handlers) putTailscale(ctx context.Context, in *putTailscaleInput) (*tailscaleOutput, error) {
	b := in.Body
	err := h.writeUpstream(ctx, in.ID, nodeapi.TailscaleKind, func(q *db.Queries) (any, error) {
		var ts nodeapi.Tailscale
		ok, err := readUpstream(ctx, q, in.ID, nodeapi.TailscaleKind, &ts)
		if err != nil {
			return nil, err
		}
		// Never reuse an existing device identity across control servers or
		// pass its saved key to a new server. One-time keys cannot re-enrol.
		if b.AuthKey != nil {
			ts.AuthKey = *b.AuthKey
			var id [16]byte
			rand.Read(id[:])
			ts.StateID = hex.EncodeToString(id[:])
		} else if !ok || ts.ControlURL != b.ControlURL || ts.Hostname != b.Hostname ||
			ts.Ephemeral != b.Ephemeral || !slices.Equal(ts.AdvertiseTags, b.AdvertiseTags) {
			return nil, fieldErr("body.auth_key", "tailscale_key_required")
		}
		ts.TailscaleOptions = b.TailscaleOptions
		if field := ts.InvalidField(); field != "" {
			return nil, fieldErr("body."+field, "tailscale_invalid")
		}
		return &ts, nil
	})
	if err != nil {
		return nil, err
	}
	return h.getTailscale(ctx, &nodeIDInput{ID: in.ID})
}

func (h *handlers) deleteTailscale(ctx context.Context, in *nodeIDInput) (*struct{}, error) {
	return nil, h.writeUpstream(ctx, in.ID, nodeapi.TailscaleKind, nil)
}
