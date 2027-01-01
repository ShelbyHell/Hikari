package api

import (
	"context"
	"database/sql"
	"errors"

	"github.com/danielgtaylor/huma/v2"

	"mikan/internal/panel/domain"
	"mikan/internal/panel/presets"
	"mikan/internal/proto"
)

type CoreCompatibility struct {
	MinimumClient string `json:"minimum_client_mihomo,omitempty" doc:"Минимальная версия mihomo в клиентском приложении"`
	MinimumNode   string `json:"minimum_node_mihomo,omitempty" doc:"Минимальная версия mihomo на ноде"`
	NodeMihomo    string `json:"node_mihomo,omitempty" doc:"Версия mihomo из последнего ответа ноды"`
	Status        string `json:"node_core_status" enum:"ok,too_old,unknown,offline" doc:"Проверка совместимости по версии ядра ноды"`
}

func compatibility(c domain.NodeCore, n proto.Needs) CoreCompatibility {
	need := n.MihomoNode()
	v := CoreCompatibility{MinimumClient: n.MihomoClient(true).Release(), MinimumNode: need.Release(), NodeMihomo: c.Version.Release()}
	switch {
	case c.Offline:
		v.Status = "offline"
	case !c.Version.Known() || !need.Known():
		v.Status = "unknown"
	case c.TooOld(need):
		v.Status = "too_old"
	default:
		v.Status = "ok"
	}
	return v
}

type PresetView struct {
	presets.Info
	CoreCompatibility
	SnellVariants []SnellCompatibility `json:"snell_variants,omitempty" doc:"Требования при изменении версии Snell и включении userkey"`
}

type SnellCompatibility struct {
	Version int  `json:"version"`
	UserKey bool `json:"userkey"`
	CoreCompatibility
}

type presetsInput struct {
	NodeID int64 `query:"node_id" minimum:"1" doc:"Нода для проверки совместимости. По умолчанию своя нода панели"`
}

type presetsOutput struct{ Body []PresetView }

func (h *handlers) listPresets(ctx context.Context, in *presetsInput) (*presetsOutput, error) {
	id := in.NodeID
	if id == 0 {
		id = 1
	} else if _, err := h.d.Store.Q.GetNode(ctx, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, huma.Error422UnprocessableEntity("unknown_node", &huma.ErrorDetail{Location: "query.node_id", Message: "unknown_node"})
		}
		return nil, err
	}
	core := h.d.Inbounds.NodeCore(id)
	out := &presetsOutput{Body: make([]PresetView, 0, len(presets.All))}
	for _, p := range presets.All {
		v := PresetView{Info: p, CoreCompatibility: compatibility(core, p.Needs())}
		if p.Type == "snell" {
			for version := 1; version <= 6; version++ {
				n := proto.Needs{Type: p.Type, SnellVersion: version}
				v.SnellVariants = append(v.SnellVariants, SnellCompatibility{Version: version, CoreCompatibility: compatibility(core, n)})
				if version == 6 {
					n.SnellUserKey = true
					v.SnellVariants = append(v.SnellVariants, SnellCompatibility{Version: version, UserKey: true, CoreCompatibility: compatibility(core, n)})
				}
			}
		}
		out.Body = append(out.Body, v)
	}
	return out, nil
}
