package api

import (
	"encoding/json"
	"net/http"
	"testing"

	"mikan/internal/nodeapi"
)

func TestRelayLatencies(t *testing.T) {
	f := newSpeedFixture(t)
	const path = "/api/v1/nodes/1/relay-latencies"
	get := func(state string) []nodeapi.RelayLatency {
		t.Helper()
		var out relayLatenciesOutput
		code, body := f.call(http.MethodGet, path)
		if code != 200 || json.Unmarshal([]byte(body), &out.Body) != nil || out.Body.State != state || out.Body.Items == nil {
			t.Fatalf("%d %s", code, body)
		}
		return out.Body.Items
	}
	ms := 14.25
	f.nodes.latencies = []nodeapi.RelayLatency{
		{NodeID: 1, State: "ok", Milliseconds: &ms},
		{NodeID: 2, State: "ok", Milliseconds: &ms},
		{NodeID: 3, State: "failed", Milliseconds: &ms},
		{NodeID: 4, State: "other"},
	}
	if r := get("ok"); len(r) != 3 || r[0].NodeID != 2 || r[0].Milliseconds == nil || *r[0].Milliseconds != ms || r[1].Milliseconds != nil || r[2].State != "unknown" {
		t.Fatal(r)
	}
	f.nodes.err = &nodeapi.StatusError{Status: http.StatusNotFound}
	get("unsupported")
	f.nodes.err = nodeapi.ErrUnavailable
	get("offline")
}
