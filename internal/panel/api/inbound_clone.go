package api

import (
	"context"
	"errors"

	"github.com/danielgtaylor/huma/v2"

	"mikan/internal/nodeapi"
	"mikan/internal/panel/domain"
	"mikan/internal/proto"
)

type cloneInboundInput struct {
	ID   int64 `path:"id" minimum:"1"`
	Body struct {
		NodeID  int64  `json:"node_id" minimum:"1" doc:"Нода для копии"`
		Port    string `json:"port,omitempty" pattern:"^[0-9]{1,5}(-[0-9]{1,5})?$" doc:"Порт или диапазон. Пустое поле сохраняет свободный порт исходного подключения или подбирает замену"`
		Enabled bool   `json:"enabled,omitempty" doc:"Сразу включить копию"`
	}
}

// The response and audit record identify the copy without carrying either template.
type cloneInboundOutput struct {
	Body struct {
		ID      int64  `json:"id"`
		NodeID  int64  `json:"node_id"`
		Name    string `json:"name"`
		Port    string `json:"port"`
		Enabled bool   `json:"enabled"`
	}
}

func (h *handlers) cloneInbound(ctx context.Context, in *cloneInboundInput) (*cloneInboundOutput, error) {
	b := in.Body
	row, err := h.d.Inbounds.Clone(ctx, in.ID, b.NodeID, b.Port, b.Enabled)
	if err != nil {
		var pe *proto.Error
		var ne *nodeapi.Error
		switch {
		case errors.Is(err, domain.ErrCloneSameNode):
			return nil, fieldErr("body.node_id", "clone_same_node")
		case errors.Is(err, domain.ErrClonePort):
			return nil, huma.Error409Conflict("clone_port_busy", &huma.ErrorDetail{Location: "body.port", Message: "clone_port_busy"})
		case errors.As(err, &pe), errors.As(err, &ne):
			// A YAML or node parser error can quote a credential.
			return nil, fieldErr("body.config", "clone_invalid_config")
		}
		return nil, inboundError(err, false)
	}
	h.d.Changes.SlotsChanged()
	h.audit(ctx, sessionOf(ctx).AdminID, "inbound.clone", "inbound", row.Name, map[string]any{
		"source_id": in.ID, "id": row.ID, "node_id": row.NodeID, "port": row.Port, "enabled": row.Enabled != 0,
	})
	out := &cloneInboundOutput{}
	out.Body.ID, out.Body.NodeID, out.Body.Name = row.ID, row.NodeID, row.Name
	out.Body.Port, out.Body.Enabled = row.Port, row.Enabled != 0
	return out, nil
}
