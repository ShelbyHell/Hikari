package nodeapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestProtocolActivityLegacy(t *testing.T) {
	now := time.Now().Unix()
	old := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/activity" || r.URL.Query().Get("view") != "protocols" {
			t.Errorf("unexpected path %s", r.URL)
		}
		_ = json.NewEncoder(w).Encode(Activity{Clients: []ClientActivity{
			{Slot: "s", IP: "192.0.2.1", Seen: map[string]int64{"a": now, "stale": now - 600}},
			{Slot: "s", IP: "192.0.2.2", Seen: map[string]int64{"a": now, "future": now + 3600}},
		}})
	}))
	defer old.Close()
	c := Client{hc: old.Client(), base: old.URL}
	got, err := c.ProtocolActivity(t.Context())
	_, ok := got.ByInbound["a"]["s"]
	if err != nil || !ok || !got.RecentOnly || len(got.ByInbound) != 1 || len(got.ByInbound["a"]) != 1 || got.Shared != nil {
		t.Fatalf("got %+v %v", got, err)
	}
}
