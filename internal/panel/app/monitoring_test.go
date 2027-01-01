package app

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"mikan/internal/panel/api"
	"mikan/internal/panel/domain"
	"mikan/internal/panel/store/db"
)

func TestNodeHistory(t *testing.T) {
	h := newHarness(t)
	if err := domain.Seed(t.Context(), h.st, h.now); err != nil {
		t.Fatal(err)
	}
	const path = "/" + adminPath + "/api/v1/nodes/1/history?range="
	get := func(url string, status int) []byte {
		t.Helper()
		resp, body := h.do(http.MethodGet, url, nil, nil)
		if resp.StatusCode != status {
			t.Fatalf("%s: %d %s", url, resp.StatusCode, body)
		}
		return body
	}
	get(path+"24h", http.StatusUnauthorized)
	if resp, _ := h.login(password, ""); resp.StatusCode != http.StatusOK {
		t.Fatal("login")
	}
	get(path+"wrong", http.StatusUnprocessableEntity)
	get("/"+adminPath+"/api/v1/nodes/999/history", http.StatusNotFound)
	var empty struct {
		Uptime  *float64
		Missing int
	}
	if err := json.Unmarshal(get(path+"24h", 200), &empty); err != nil || empty.Uptime != nil || empty.Missing != 2880 {
		t.Fatalf("no observations: %+v, %v", empty, err)
	}
	add := func(age time.Duration, sample string) {
		t.Helper()
		if err := h.st.Q.RecordNodeSamples(t.Context(), db.RecordNodeSamplesParams{
			SampledAt: h.now.Add(-age).Truncate(30 * time.Second).Unix(), Samples: json.RawMessage("[" + sample + "]"),
		}); err != nil {
			t.Fatal(err)
		}
	}
	// An early tick in the open interval must not displace a completed check.
	add(0, `{"node_id":1,"reachable":false}`)
	add(3*time.Minute, `{"node_id":1,"reachable":true}`)
	add(2*time.Minute, `{"node_id":1,"reachable":true,"cpu":0,"ram":90}`)
	add(time.Minute, `{"node_id":1,"reachable":true,"cpu":60,"ram":70}`)
	add(30*time.Second, `{"node_id":1,"reachable":false}`)
	add(25*time.Hour, `{"node_id":1,"reachable":true,"cpu":30,"ram":40}`)
	add(31*24*time.Hour, `{"node_id":1,"reachable":true,"cpu":99,"ram":99}`)
	for _, tc := range []struct {
		rng                    string
		length, step, measured int
	}{
		{"24h", 144, 600, 2}, {"7d", 168, 3600, 3}, {"30d", 120, 21600, 3},
	} {
		var body struct {
			Checks, Successes, Missing int
			Uptime                     *float64
			Step                       int                    `json:"step_seconds"`
			Points                     []api.NodeHistoryPoint `json:"points"`
		}
		if err := json.Unmarshal(get(path+tc.rng, 200), &body); err != nil {
			t.Fatal(err)
		}
		if len(body.Points) != tc.length || body.Step != tc.step {
			t.Fatalf("%s: %d points, step %d", tc.rng, len(body.Points), body.Step)
		}
		measured := 0
		for _, p := range body.Points {
			measured += int(p.Measurements)
		}
		first, last := body.Points[0], body.Points[tc.length-1]
		if last.Checks != 4 || last.Successes != 3 || body.Checks != tc.measured+2 || body.Successes != body.Checks-1 ||
			body.Missing != tc.length*tc.step/30-body.Checks || body.Uptime == nil || *body.Uptime != 100*float64(body.Successes)/float64(body.Checks) {
			t.Fatalf("%s: checks=%d successes=%d missing=%d uptime=%v last=%+v", tc.rng, body.Checks, body.Successes, body.Missing, body.Uptime, last)
		}
		if measured != tc.measured || first.CPU != nil || first.RAM != nil || last.CPU == nil || *last.CPU != 30 || last.RAM == nil || *last.RAM != 80 || last.Measurements != 2 {
			t.Fatalf("%s: count=%d first=%+v last=%+v", tc.rng, measured, first, last)
		}
	}
	// All 2,880 completed slots present, no tick yet in the current slot.
	end := h.now.Truncate(30 * time.Second).Unix()
	if _, err := h.st.DB.ExecContext(t.Context(), "DELETE FROM node_samples WHERE node_id=1"); err != nil {
		t.Fatal(err)
	}
	if _, err := h.st.DB.ExecContext(t.Context(), `
		INSERT INTO node_samples (node_id,sampled_at,reachable)
		SELECT 1, t, true FROM generate_series($1::bigint - 86400,$1::bigint - 30,30) AS t`, end); err != nil {
		t.Fatal(err)
	}
	var complete struct {
		Checks, Missing int
		Uptime          float64
	}
	if err := json.Unmarshal(get(path+"24h", 200), &complete); err != nil || complete.Checks != 2880 || complete.Missing != 0 || complete.Uptime != 100 {
		t.Fatalf("completed intervals: %+v, %v", complete, err)
	}
}
