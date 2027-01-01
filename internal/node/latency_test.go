package node

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"mikan/internal/nodeapi"
)

func TestRelayLatencies(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port
	proxy := json.RawMessage(fmt.Sprintf(`{"type":"vless","server":"127.0.0.1","port":%d,"reality-opts":{"public-key":"test"}}`, port))
	e := &Engine{}
	handler := Handler(e, slog.Default())
	check := func() []nodeapi.RelayLatency {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/v1/relay-latencies?server=ignored&port=80", nil)
		resp := httptest.NewRecorder()
		handler.ServeHTTP(resp, req)
		var results []nodeapi.RelayLatency
		if resp.Code != 200 || strings.Contains(resp.Body.String(), "127.0.0.1") || json.Unmarshal(resp.Body.Bytes(), &results) != nil {
			t.Fatalf("%d %s", resp.Code, resp.Body.String())
		}
		return results
	}
	if r := check(); len(r) != 0 {
		t.Fatal(r)
	}
	targets := relayTargets([]nodeapi.Exit{
		{Name: "NODE-2", Proxy: proxy},
		{Name: "WARP", Proxy: proxy},
		{Name: "NODE-3", Proxy: json.RawMessage(`{"type":"vless","server":"192.0.2.1","port":9}`)},
	}, false)
	if targets[0].network != "tcp4" {
		t.Fatal("IPv6 disabled")
	}
	e.shown.Store(&shownState{relays: targets})
	r := check()
	if len(r) != 2 || r[0].NodeID != 2 || r[0].State != "ok" || r[0].Milliseconds == nil || r[0].CheckedAt == nil || r[1].State != "unknown" || r[1].Milliseconds != nil {
		t.Fatalf("results: %+v", r)
	}
	ln.Close()
	if cached := check(); cached[0].State != "ok" || !cached[0].CheckedAt.Equal(*r[0].CheckedAt) {
		t.Fatalf("cache: %+v", cached)
	}
	e.shown.Store(&shownState{relays: []relayTarget{{id: 4, network: "tcp", address: targets[0].address}}})
	if r := check(); len(r) != 1 || r[0].State != "failed" || r[0].Milliseconds != nil {
		t.Fatalf("closed: %+v", r)
	}
	e.shown.Store(&shownState{})
	if r := check(); len(r) != 0 {
		t.Fatal(r)
	}
}

func TestRelayLatencyRefreshOrder(t *testing.T) {
	recent := time.Now().Add(-2 * time.Minute)
	older := recent.Add(-time.Hour)
	targets := []relayTarget{{id: 1, address: "a"}, {id: 2, address: "b"}, {id: 3, address: "c"}, {id: 4}, {id: 5, address: "d"}}
	cache := relayMeasurements{last: map[relayTarget]nodeapi.RelayLatency{
		targets[0]: {CheckedAt: &recent},
		targets[1]: {CheckedAt: &older},
		targets[2]: {State: "unknown"},
	}}
	e := &Engine{}
	e.shown.Store(&shownState{relays: targets})
	e.latencies.last = cache.last
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if r := e.relayLatencies(ctx); r[0].CheckedAt != nil || r[0].State != "unknown" {
		t.Fatalf("expired result: %+v", r[0])
	}
	if order := e.latencies.refreshOrder(targets); !slices.Equal(order, []int{2, 4, 1, 0}) {
		t.Fatal(order)
	}
}
