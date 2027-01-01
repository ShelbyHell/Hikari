package app

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestNodeLoadThresholdsAPI(t *testing.T) {
	h := newHarness(t)
	if resp, _ := h.login(password, ""); resp.StatusCode != http.StatusOK {
		t.Fatal("login")
	}
	const path = "/" + adminPath + "/api/v1/telegram"
	csrf := map[string]string{"X-CSRF-Token": h.csrf}
	check := func(cpu, ram int) {
		t.Helper()
		resp, body := h.do(http.MethodGet, path, nil, nil)
		var v struct {
			Infrastructure struct {
				CPU *int `json:"cpu_threshold"`
				RAM *int `json:"ram_threshold"`
			} `json:"infrastructure"`
		}
		if resp.StatusCode != http.StatusOK || json.Unmarshal(body, &v) != nil ||
			v.Infrastructure.CPU == nil || *v.Infrastructure.CPU != cpu ||
			v.Infrastructure.RAM == nil || *v.Infrastructure.RAM != ram {
			t.Fatalf("want CPU %d, RAM %d: %d %s", cpu, ram, resp.StatusCode, body)
		}
	}
	patch := func(fields map[string]any, status int) {
		t.Helper()
		resp, body := h.do(http.MethodPatch, path, map[string]any{"infrastructure": fields}, csrf)
		if resp.StatusCode != status {
			t.Fatalf("PATCH %v: %d %s", fields, resp.StatusCode, body)
		}
	}
	check(0, 0)
	patch(map[string]any{"cpu_threshold": 90, "ram_threshold": 100}, http.StatusOK)
	patch(map[string]any{"cpu_threshold": 1}, http.StatusOK)
	check(1, 100)
	for _, bad := range []map[string]any{
		{"cpu_threshold": -1}, {"ram_threshold": 101, "cpu_threshold": 30}, {"cpu_threshold": 87.5},
	} {
		patch(bad, http.StatusUnprocessableEntity)
	}
	check(1, 100)
	patch(map[string]any{"ram_threshold": 0}, http.StatusOK)
	check(1, 0)
}
