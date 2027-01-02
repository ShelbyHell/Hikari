package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"

	"github.com/danielgtaylor/huma/v2"

	"mikan/internal/nodeapi"
	"mikan/internal/panel/store/db"
)

type UpstreamStatus struct {
	Configured bool     `json:"configured"`
	Supported  *bool    `json:"supported,omitempty" doc:"Поддержка в текущей сборке ноды. Нет значения, пока нода не ответила."`
	Inbounds   []string `json:"inbounds" doc:"Подключения, использующие этот выход"`
}

func (h *handlers) upstreamSupport(id int64, kind string) *bool {
	if h.d.Nodes != nil {
		if v, ok := h.d.Nodes.Health(id); ok && v.OK {
			return new(slices.Contains(v.Health.Outbounds, kind))
		}
	}
	return nil
}

func readUpstream(ctx context.Context, q *db.Queries, id int64, kind string, dst any) (bool, error) {
	raw, err := q.GetNodeOutbound(ctx, db.GetNodeOutboundParams{NodeID: id, Kind: kind})
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, json.Unmarshal([]byte(raw), dst)
}

func (h *handlers) upstreamStatus(ctx context.Context, id int64, kind string, dst any) (UpstreamStatus, error) {
	var v UpstreamStatus
	if _, err := h.getNode(ctx, id); err != nil {
		return v, err
	}
	var err error
	v.Configured, err = readUpstream(ctx, h.d.Store.Q, id, kind, dst)
	if err != nil {
		return v, err
	}
	v.Supported = h.upstreamSupport(id, kind)
	v.Inbounds, err = h.d.Store.Q.NodeOutboundUsers(ctx, db.NodeOutboundUsersParams{NodeID: id, Outbound: kind})
	return v, err
}

// A nil edit deletes the profile. Serialize the in-use check with changes to
// the inbound's exit and read any retained secrets in the same transaction.
func (h *handlers) writeUpstream(ctx context.Context, id int64, kind string, edit func(*db.Queries) (any, error)) error {
	if _, err := h.getNode(ctx, id); err != nil {
		return err
	}
	err := h.d.Store.Tx(ctx, func(q *db.Queries) error {
		if edit == nil {
			names, err := q.NodeOutboundUsers(ctx, db.NodeOutboundUsersParams{NodeID: id, Outbound: kind})
			if err != nil {
				return err
			}
			if len(names) > 0 {
				return huma.Error409Conflict("outbound_in_use")
			}
			return q.DeleteNodeOutbound(ctx, db.DeleteNodeOutboundParams{NodeID: id, Kind: kind})
		}
		v, err := edit(q)
		if err != nil {
			return err
		}
		raw, err := json.Marshal(v)
		if err != nil {
			return err
		}
		return q.SaveNodeOutbound(ctx, db.SaveNodeOutboundParams{NodeID: id, Kind: kind, Config: string(raw)})
	})
	if err != nil {
		return err
	}
	h.audit(ctx, sessionOf(ctx).AdminID, "node.outbound", "node", strconv.FormatInt(id, 10), map[string]any{"kind": kind, "deleted": edit == nil})
	h.d.Changes.SlotsChanged()
	return nil
}

type gostRelayOutput struct {
	Body struct {
		UpstreamStatus
		Settings    *nodeapi.GostOptions `json:"settings,omitempty"`
		HasPassword bool                 `json:"has_password"`
		HasHeaders  bool                 `json:"has_headers"`
	}
}

type putGostRelayInput struct {
	ID   int64 `path:"id" minimum:"1"`
	Body struct {
		nodeapi.GostOptions
		Password *string            `json:"password,omitempty" doc:"Не указывайте, чтобы сохранить пароль. Пустая строка удаляет его."`
		Headers  *map[string]string `json:"headers,omitempty" doc:"Дополнительные заголовки WebSocket. Пустой объект удаляет их. Значения не возвращаются."`
	}
}

func (h *handlers) registerUpstreams() {
	h.registerTailscale()
	const path = "/api/v1/nodes/{id}/gost-relay"
	huma.Register(h.api, upstreamOperation("get-node-gost", http.MethodGet, path, "Настройки GOST Relay ноды"), h.getGostRelay)
	huma.Register(h.api, upstreamOperation("put-node-gost", http.MethodPut, path, "Настроить GOST Relay ноды"), h.putGostRelay)
	huma.Register(h.api, upstreamOperation("delete-node-gost", http.MethodDelete, path, "Удалить GOST Relay ноды"), h.deleteGostRelay)
}

func upstreamOperation(id, method, path, summary string) huma.Operation {
	return huma.Operation{OperationID: id, Method: method, Path: path, Summary: summary, Tags: []string{"node"}, Metadata: sessionOnly, Extensions: sessionOnlyExt}
}

func (h *handlers) getGostRelay(ctx context.Context, in *nodeIDInput) (*gostRelayOutput, error) {
	var g nodeapi.GostRelay
	v, err := h.upstreamStatus(ctx, in.ID, nodeapi.GostRelayKind, &g)
	if err != nil {
		return nil, err
	}
	out := &gostRelayOutput{}
	out.Body.UpstreamStatus = v
	if v.Configured {
		out.Body.Settings = &g.GostOptions
		out.Body.HasPassword = g.Password != ""
		out.Body.HasHeaders = len(g.Headers) > 0
	}
	return out, nil
}

func (h *handlers) putGostRelay(ctx context.Context, in *putGostRelayInput) (*gostRelayOutput, error) {
	b := in.Body
	err := h.writeUpstream(ctx, in.ID, nodeapi.GostRelayKind, func(q *db.Queries) (any, error) {
		var g nodeapi.GostRelay
		if _, err := readUpstream(ctx, q, in.ID, nodeapi.GostRelayKind, &g); err != nil {
			return nil, err
		}
		// Never silently send stored credentials to a new destination.
		changed := g.Server != b.Server || g.Port != b.Port || g.TLS != b.TLS || g.SNI != b.SNI || g.WS != b.WS || g.Host != b.Host || g.Path != b.Path
		if b.Password != nil {
			g.Password = *b.Password
		} else if changed && g.Password != "" {
			return nil, fieldErr("body.password", "outbound_reenter")
		}
		if !b.WS {
			g.Headers = nil
		} else if b.Headers != nil {
			g.Headers = *b.Headers
		} else if changed && len(g.Headers) > 0 {
			return nil, fieldErr("body.headers", "outbound_reenter")
		}
		g.GostOptions = b.GostOptions
		if field := g.InvalidField(); field != "" {
			return nil, fieldErr("body."+field, "gost_invalid")
		}
		return &g, nil
	})
	if err != nil {
		return nil, err
	}
	return h.getGostRelay(ctx, &nodeIDInput{ID: in.ID})
}

func (h *handlers) deleteGostRelay(ctx context.Context, in *nodeIDInput) (*struct{}, error) {
	return nil, h.writeUpstream(ctx, in.ID, nodeapi.GostRelayKind, nil)
}
