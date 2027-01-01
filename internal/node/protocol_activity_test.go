package node

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"mikan/internal/nodeapi"
)

func TestProtocolActivity(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	r := NewRegistry("e", 0, time.Minute, func() time.Time { return now })
	r.SetSlots([]nodeapi.Slot{{Name: "s1", UUID: "private-uuid"}})
	r.SetPolicies("e", []nodeapi.Policy{{Slot: "s1", Allowed: true, Inbounds: []string{"old", "vless", "hy"}, QuotaRemaining: -1}})
	r.SetShared([]string{"snell"})
	r.admit("s1", "old", "192.0.2.1", false)
	s := r.admit("s1", "vless", "192.0.2.1", true)
	c := &countingConn{slot: s, inName: "vless", ip: "192.0.2.1"}
	s.addConn(c)
	s.addConn(&countingConn{slot: s, inName: "vless", ip: "192.0.2.2"})
	shared := r.admit("", "snell", "192.0.2.2", true)
	shared.addConn(&countingConn{slot: shared, inName: "snell"})
	now = now.Add(nodeapi.ProtocolWindow + time.Minute)
	r.admit("s1", "hy", "192.0.2.1", false)
	r.admit("s1", "hy", "192.0.2.2", false)
	r.admit("s1", "blocked", "192.0.2.3", false)
	h := Handler(&Engine{Reg: r}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/v1/activity?view=protocols", nil))
	var got nodeapi.ProtocolActivity
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &got) != nil || strings.Contains(w.Body.String(), "192.0.2.") || strings.Contains(w.Body.String(), "private-uuid") {
		t.Fatalf("protocol activity: %d %s", w.Code, w.Body)
	}
	want := nodeapi.ProtocolActivity{ByInbound: map[string]map[string]int{"hy": {"s1": 0}, "vless": {"s1": 2}}, Shared: map[string]int{"snell": 1}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	s.closeConn(c, now)
	if got := r.ProtocolActivity().ByInbound["vless"]["s1"]; got != 1 {
		t.Fatalf("closed stream still counted: %d", got)
	}
	if len(r.Activity().Clients) != 2 {
		t.Fatal("statistics changed ordinary activity")
	}
}
