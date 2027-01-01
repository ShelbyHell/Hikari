package api

import (
	"cmp"
	"context"
	"errors"
	"math"
	"net/http"
	"slices"
	"time"

	"mikan/internal/nodeapi"
	"mikan/internal/panel/store/db"
	"mikan/internal/proto"
)

// Missing counts are unknown. In particular, a shared listener can have open
// streams but cannot say who owns them, even when the client supplied a name.
type ProtocolCounts struct {
	Users   *int   `json:"users,omitempty" doc:"Уникальные пользователи с индивидуальными ключами"`
	Devices *int   `json:"devices,omitempty" doc:"Уникальные ключи привязанных устройств"`
	TCP     *int64 `json:"tcp,omitempty" doc:"Открытые TCP-потоки, в том числе внутри туннелей"`
}

type NodeProtocolRow struct {
	Protocol string `json:"protocol" doc:"Тип протокола, все включённые подключения этого типа вместе"`
	Shared   bool   `json:"shared" doc:"Один ключ для всех пользователей"`
	ProtocolCounts
}

type nodeProtocolStatsOutput struct {
	Body struct {
		Status        string            `json:"status" enum:"ok,recent_only,node_too_old,node_unavailable" doc:"recent_only — только недавние подключения, без открытых TCP-потоков"`
		WindowSeconds int               `json:"window_seconds" doc:"Период учёта новых TCP-потоков и UDP-пакетов. Открытые TCP-потоки учитываются независимо от возраста."`
		At            *time.Time        `json:"at,omitempty" doc:"Когда панель получила наблюдения"`
		Unmapped      bool              `json:"unmapped" doc:"Часть ключей уже не принадлежит пользователям панели и исключена из числа пользователей и устройств"`
		Items         []NodeProtocolRow `json:"items"`
		Total         ProtocolCounts    `json:"total" doc:"Уникальные пользователи и устройства по всем протоколам и сумма TCP-потоков"`
	}
}

func (h *handlers) nodeProtocolStats(ctx context.Context, in *nodeIDInput) (*nodeProtocolStatsOutput, error) {
	if _, err := h.getNode(ctx, in.ID); err != nil {
		return nil, err
	}
	out := &nodeProtocolStatsOutput{}
	out.Body.WindowSeconds = int(nodeapi.ProtocolWindow / time.Second)
	out.Body.Items = []NodeProtocolRow{}
	out.Body.Status = "node_unavailable"
	if h.d.Nodes == nil {
		return out, nil
	}
	act, err := h.d.Nodes.ProtocolActivity(ctx, in.ID)
	if err != nil {
		var se *nodeapi.StatusError
		if errors.As(err, &se) && se.Status == http.StatusNotFound {
			out.Body.Status = "node_too_old"
		}
		return out, nil
	}
	rows, err := h.d.Store.Q.ListNodeInbounds(ctx, in.ID)
	if err != nil {
		return nil, err
	}

	// Resolve only on the panel. The same account can use several device
	// slots, plus its own keys. IPs and raw identifiers never enter the view.
	owners := map[string]int64{}
	devices := map[string]bool{}
	if len(act.ByInbound) > 0 {
		users, err := h.d.Store.Q.ListSlotUsers(ctx)
		if err != nil {
			return nil, err
		}
		for _, u := range users {
			owners[u.SlotName] = u.UserID
		}
		bound, err := h.d.Store.Q.ListDeviceSlots(ctx)
		if err != nil {
			return nil, err
		}
		for _, d := range bound {
			devices[d.SlotName] = owners[d.SlotName] == d.UserID
		}
	}

	out.Body.At = new(h.d.Now().UTC())
	out.Body.Status = "ok"
	if act.RecentOnly {
		out.Body.Status = "recent_only"
	}
	out.Body.Items, out.Body.Total, out.Body.Unmapped = protocolTotals(rows, act, owners, devices)
	return out, nil
}

func protocolTotals(rows []db.Inbound, act nodeapi.ProtocolActivity, owners map[string]int64, devices map[string]bool) ([]NodeProtocolRow, ProtocolCounts, bool) {
	type tally struct {
		users   map[int64]bool
		devices map[string]bool
		tcp     int64
	}
	makeTally := func() *tally { return &tally{users: map[int64]bool{}, devices: map[string]bool{}} }
	total := makeTally()
	byType := map[string]*tally{}
	identified, unmapped := false, false
	for _, in := range rows {
		if in.Enabled == 0 {
			continue
		}
		t, err := proto.Parse(in.Config)
		if err != nil || t.Network() == "" {
			continue
		}
		typ := t.Type()
		if byType[typ] == nil {
			byType[typ] = makeTally()
		}
		row := byType[typ]
		if proto.Shared(typ) {
			row.tcp += int64(clampStreams(act.Shared[in.Name]))
			continue
		}
		identified = true
		for slot, streams := range act.ByInbound[in.Name] {
			row.tcp += int64(clampStreams(streams))
			id, ok := owners[slot]
			if !ok {
				unmapped = true
				continue
			}
			row.users[id], total.users[id] = true, true
			if devices[slot] {
				row.devices[slot], total.devices[slot] = true, true
			}
		}
	}
	counts := func(v *tally, showUsers bool) ProtocolCounts {
		var c ProtocolCounts
		if showUsers {
			c.Users, c.Devices = new(len(v.users)), new(len(v.devices))
		}
		if !act.RecentOnly {
			c.TCP = &v.tcp
		}
		return c
	}
	items := make([]NodeProtocolRow, 0, len(byType))
	for typ, v := range byType {
		total.tcp += v.tcp
		shared := proto.Shared(typ)
		items = append(items, NodeProtocolRow{Protocol: typ, Shared: shared, ProtocolCounts: counts(v, !shared)})
	}
	slices.SortFunc(items, func(a, b NodeProtocolRow) int {
		x, y := byType[a.Protocol], byType[b.Protocol]
		return cmp.Or(cmp.Compare(len(y.users), len(x.users)), cmp.Compare(y.tcp, x.tcp), cmp.Compare(a.Protocol, b.Protocol))
	})
	return items, counts(total, identified), unmapped
}

// Even an untrusted node cannot overflow the total within the response size cap.
func clampStreams(n int) int { return max(0, min(n, math.MaxInt32)) }
