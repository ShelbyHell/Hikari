package api

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"mikan/internal/panel/domain"
	"mikan/internal/panel/settings"
	"mikan/internal/panel/store/db"
)

type inboundOrderOutput struct {
	Body struct {
		IDs        []int64 `json:"ids" doc:"Все подключения в порядке выдачи до применения ограничений пользователя и приложения"`
		DefaultIDs []int64 `json:"default_ids" doc:"Порядок по нодам и времени создания подключений"`
		Custom     bool    `json:"custom" doc:"Включён ручной порядок подключений"`
	}
}

type orderInboundsInput struct {
	Body struct {
		IDs []int64 `json:"ids" minItems:"1" doc:"Все подключения всех нод, включая отключённые, каждое ровно один раз"`
	}
}

func (h *handlers) registerInboundOrder() {
	const path = "/api/v1/inbounds/order"
	tags := []string{"inbounds"}
	huma.Register(h.api, huma.Operation{OperationID: "get-inbound-order", Method: http.MethodGet, Path: path, Tags: tags, Summary: "Порядок подключений в подписках"}, h.getInboundOrder)
	huma.Register(h.api, huma.Operation{OperationID: "order-inbounds", Method: http.MethodPut, Path: path, Tags: tags, Summary: "Изменить порядок подключений в подписках", DefaultStatus: http.StatusNoContent}, h.orderInbounds)
	huma.Register(h.api, huma.Operation{OperationID: "reset-inbound-order", Method: http.MethodDelete, Path: path, Tags: tags, Summary: "Вернуть порядок подключений по нодам", DefaultStatus: http.StatusNoContent}, h.resetInboundOrder)
}

func (h *handlers) getInboundOrder(ctx context.Context, _ *struct{}) (*inboundOrderOutput, error) {
	rows, err := h.d.Store.Q.ListInbounds(ctx)
	if err != nil {
		return nil, err
	}
	nodes, err := h.d.Store.Q.ListNodes(ctx)
	if err != nil {
		return nil, err
	}
	order, _, err := settings.Get[[]int64](ctx, h.d.Settings, settings.KeyInboundOrder)
	if err != nil {
		return nil, err
	}
	nodeIDs := make([]int64, len(nodes))
	for i, n := range nodes {
		nodeIDs[i] = n.ID
	}
	domain.SortForSubscription(rows, nodeIDs, func(in db.Inbound) int64 { return in.NodeID })
	out := &inboundOrderOutput{}
	out.Body.DefaultIDs = make([]int64, len(rows))
	for i, row := range rows {
		out.Body.DefaultIDs[i] = row.ID
	}
	out.Body.Custom = len(order) > 0
	out.Body.IDs = out.Body.DefaultIDs
	if out.Body.Custom {
		out.Body.IDs = append([]int64{}, out.Body.DefaultIDs...)
		domain.SortForSubscription(out.Body.IDs, order, func(id int64) int64 { return id })
	}
	return out, nil
}

func (h *handlers) orderInbounds(ctx context.Context, in *orderInboundsInput) (*struct{}, error) {
	ids := in.Body.IDs
	err := h.d.Store.Tx(ctx, func(q *db.Queries) error {
		rows, err := q.ListInbounds(ctx)
		if err != nil {
			return err
		}
		// Reject stale or partial lists. Reordering never grants access or changes a listener.
		remaining := make(map[int64]bool, len(rows))
		for _, row := range rows {
			remaining[row.ID] = true
		}
		for _, id := range ids {
			if !remaining[id] {
				return fieldErrValue("body.ids", "inbound_order_mismatch", id)
			}
			delete(remaining, id)
		}
		if len(remaining) != 0 {
			return fieldErr("body.ids", "inbound_order_mismatch")
		}
		return settings.Set(ctx, settings.New(q), settings.KeyInboundOrder, ids)
	})
	if err != nil {
		return nil, err
	}
	h.audit(ctx, sessionOf(ctx).AdminID, "inbound.order", "inbound", "", map[string]any{"ids": ids})
	return nil, nil
}

func (h *handlers) resetInboundOrder(ctx context.Context, _ *struct{}) (*struct{}, error) {
	if err := settings.Set(ctx, h.d.Settings, settings.KeyInboundOrder, []int64{}); err != nil {
		return nil, err
	}
	h.audit(ctx, sessionOf(ctx).AdminID, "inbound.order.reset", "inbound", "", nil)
	return nil, nil
}
