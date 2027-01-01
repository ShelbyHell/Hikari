package app

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"

	"mikan/internal/panel/domain"
)

// Check the full path from the admin form's preset identifiers to the profile
// fetched by the same subscriber with different client versions.
func TestMihomoPresetsOverHTTP(t *testing.T) {
	k := newKeyHarness(t)
	for _, tc := range []struct {
		id, network string
		shared      bool
	}{
		{"sudoku", "tcp", true},
		{"sudoku_v2", "tcp+udp", false},
		{"naive", "tcp", false},
		{"naive_quic", "udp", false},
		{"snell_v6", "tcp", true},
	} {
		resp, body := k.do(http.MethodPost, k.api+"/inbounds", map[string]any{"preset": tc.id}, k.csrf)
		var in struct {
			Network string
			Shared  bool
		}
		if resp.StatusCode != http.StatusCreated || json.Unmarshal(body, &in) != nil || in.Network != tc.network || in.Shared != tc.shared {
			t.Fatalf("create %s: HTTP %d, network %q, shared %v", tc.id, resp.StatusCode, in.Network, in.Shared)
		}
	}
	ctx := t.Context()
	tariffs, err := k.st.Q.ListTariffs(ctx)
	if err != nil || len(tariffs) < 2 {
		t.Fatalf("seeded tariffs: %v", err)
	}
	clock := func() time.Time { return k.now }
	u, err := domain.NewUsers(k.st, domain.NewPool(k.st, clock), noChanges{}, clock).Create(ctx, domain.CreateInput{Name: "App", TariffID: tariffs[1].ID})
	if err != nil {
		t.Fatal(err)
	}
	for _, version := range []string{"1.19.33", "1.19.35", "1.19.36"} {
		resp, raw := k.do(http.MethodGet, "/"+subPath+"/"+u.SubToken, nil, map[string]string{"User-Agent": "mihomo/" + version})
		var profile struct{ Proxies []map[string]any }
		if resp.StatusCode != http.StatusOK || yaml.Unmarshal(raw, &profile) != nil {
			t.Fatalf("%s: invalid profile, HTTP %d", version, resp.StatusCode)
		}
		got := map[string]bool{}
		for _, p := range profile.Proxies {
			switch p["type"] {
			case "sudoku":
				if p["server-key"] == nil {
					got["legacy"] = true
				} else {
					got["personal"] = true
				}
			case "snell":
				got["v6"] = p["version"] == 6
			case "naive":
				got["https"] = got["https"] || p["protocol"] == "https"
				got["quic"] = got["quic"] || p["protocol"] == "quic"
			}
		}
		current := version == "1.19.36"
		if !got["legacy"] || got["v6"] != (version != "1.19.33") || got["personal"] != current || got["https"] != current || got["quic"] != current {
			t.Errorf("mihomo %s received %v", version, got)
		}
	}
}
