package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"mikan/internal/nodeapi"
	"mikan/internal/panel/store/db"
)

func TestProtocolTotals(t *testing.T) {
	rows := []db.Inbound{
		{Name: "a", Enabled: 1, Config: "type: vless"},
		{Name: "b", Enabled: 1, Config: "type: vless"},
		{Name: "c", Enabled: 1, Config: "type: sudoku-v2"},
		{Name: "d", Enabled: 1, Config: "type: snell"},
		{Name: "e", Config: "type: trojan"},
	}
	act := nodeapi.ProtocolActivity{ByInbound: map[string]map[string]int{
		"a":    {"main": 1, "phone": 2, "laptop": 1},
		"b":    {"phone": 1, "other": 3},
		"c":    {"phone": 0, "retired": 1},
		"d":    {"main": 99},
		"e":    {"other": 10},
		"gone": {"main": 20},
	}, Shared: map[string]int{"d": 5}}
	owners := map[string]int64{"main": 1, "phone": 1, "laptop": 1, "other": 2}
	devices := map[string]bool{"phone": true, "laptop": true}
	items, total, unmapped := protocolTotals(rows, act, owners, devices)
	want := []NodeProtocolRow{
		{Protocol: "vless", ProtocolCounts: ProtocolCounts{Users: new(2), Devices: new(2), TCP: new(int64(8))}},
		{Protocol: "sudoku-v2", ProtocolCounts: ProtocolCounts{Users: new(1), Devices: new(1), TCP: new(int64(1))}},
		{Protocol: "snell", Shared: true, ProtocolCounts: ProtocolCounts{TCP: new(int64(5))}},
	}
	if !unmapped || !reflect.DeepEqual(items, want) || *total.Users != 2 || *total.Devices != 2 || *total.TCP != 14 {
		t.Fatalf("items %+v, total %+v", items, total)
	}
	act.RecentOnly = true
	items, total, _ = protocolTotals(rows[3:4], act, owners, devices)
	if items[0].Users != nil || items[0].Devices != nil || items[0].TCP != nil || total.Users != nil || total.TCP != nil {
		t.Fatal("shared/legacy unknown counts displayed as observations")
	}
}

// Use the authenticated HTTP fixture so the test covers node lookup, database
// bindings and exactly what a caller receives, including failures.
func (n *speedNodes) ProtocolActivity(_ context.Context, id int64) (nodeapi.ProtocolActivity, error) {
	if id != 1 {
		panic("unexpected node ID")
	}
	return n.activity, n.err
}

func TestNodeProtocolStats(t *testing.T) {
	f := newSpeedFixture(t)
	ctx := t.Context()
	slot := func() db.Slot {
		v, err := f.st.TakeFreeSlot(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	main, phone := slot(), slot()
	f.nodes.activity = nodeapi.ProtocolActivity{ByInbound: map[string]map[string]int{"private-listener": {main.Name: 2, phone.Name: 0}}}
	u, err := f.st.CreateUser(ctx, db.CreateUserParams{Name: "private-person", SubToken: "private-token", SlotID: sql.NullInt64{Valid: true, Int64: main.ID}, ResetStrategy: "none", Source: "admin"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.st.CreateBoundDevice(ctx, db.CreateBoundDeviceParams{UserID: u.ID, Hwid: "private-hwid", SlotID: phone.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err = f.st.CreateInbound(ctx, db.CreateInboundParams{NodeID: 1, Name: "private-listener", Preset: "custom", Config: "type: naive", Port: "23001"}); err != nil {
		t.Fatal(err)
	}
	path := "/api/v1/nodes/1/protocol-stats"
	for _, tc := range []struct {
		err    error
		status string
	}{
		{nil, "ok"}, {&nodeapi.StatusError{Status: http.StatusNotFound}, "node_too_old"}, {nodeapi.ErrUnavailable, "node_unavailable"},
	} {
		f.nodes.err = tc.err
		code, body := f.call(http.MethodGet, path)
		var out nodeProtocolStatsOutput
		if code != 200 || strings.Contains(body, "private-") || strings.Contains(body, main.Name) || strings.Contains(body, phone.Name) || json.Unmarshal([]byte(body), &out.Body) != nil || out.Body.Status != tc.status {
			t.Fatalf("%d %s", code, body)
		}
		if tc.err != nil {
			if out.Body.Total.Users != nil || len(out.Body.Items) != 0 || out.Body.At != nil {
				t.Fatalf("invented observations: %s", body)
			}
		} else if total := out.Body.Total; total.Users == nil || *total.Users != 1 || *total.Devices != 1 || *total.TCP != 2 {
			t.Fatalf("wrong totals: %s", body)
		}
	}
	if code, _ := f.call(http.MethodGet, "/api/v1/nodes/999999/protocol-stats"); code != 404 {
		t.Fatalf("unknown node returned %d", code)
	}
}
