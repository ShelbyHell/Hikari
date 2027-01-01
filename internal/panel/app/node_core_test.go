package app

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"mikan/internal/nodeapi"
	"mikan/internal/panel/api"
	"mikan/internal/panel/domain"
	"mikan/internal/panel/nodesync"
	"mikan/internal/panel/presets"
	"mikan/internal/panel/store/db"
)

type oldCoreNode struct{ chkNode }

func (*oldCoreNode) Health(context.Context) (nodeapi.Health, error) {
	// The application version should have no bearing on the decision.
	return nodeapi.Health{Version: "v2.0.0", Core: "mihomo v1.19.34"}, nil
}

func (*oldCoreNode) Validate(context.Context, nodeapi.ValidateRequest) error { return nil }

func TestNodeCoreAPI(t *testing.T) {
	h := newHarness(t, func(o *Options) {
		o.Connect = func(db.Node) (nodesync.Target, error) {
			return nodesync.Target{Node: &oldCoreNode{}, TLS: func() (*nodeapi.TLSFiles, string, error) {
				return &nodeapi.TLSFiles{CertPEM: "c", KeyPEM: "k"}, "", nil
			}}, nil
		}
	})
	ctx, cancel := context.WithCancel(context.Background())
	if err := domain.Seed(ctx, h.st, h.now); err != nil {
		cancel()
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		h.p.Nodes.Run(ctx)
	}()
	defer func() { cancel(); <-done }()
	waitFor(t, func() bool { hv, ok := h.p.Nodes.Health(1); return ok && hv.OK })
	if resp, _ := h.login(password, ""); resp.StatusCode != http.StatusOK {
		t.Fatal("login")
	}
	csrf := map[string]string{"X-CSRF-Token": h.csrf}
	const base = "/" + adminPath + "/api/v1"
	resp, body := h.do(http.MethodGet, base+"/presets?node_id=1", nil, nil)
	var catalog []api.PresetView
	if resp.StatusCode != http.StatusOK || json.Unmarshal(body, &catalog) != nil || len(catalog) != len(presets.All) {
		t.Fatalf("catalog: %d %s", resp.StatusCode, body)
	}
	for _, p := range catalog {
		switch p.ID {
		case "naive", "naive_quic", "sudoku_v2":
			if p.Status != "too_old" || p.NodeMihomo != "1.19.34" || p.MinimumNode != "1.19.36" || p.MinimumClient != "1.19.36" {
				t.Errorf("incompatible preset: %+v", p)
			}
		case "snell_v6":
			if p.Status != "ok" || len(p.SnellVariants) != 7 || p.SnellVariants[6].MinimumClient != "1.19.35" || p.SnellVariants[6].Status != "ok" {
				t.Errorf("Snell v6: %+v", p)
			}
		}
	}
	config, err := presets.NewConfig("naive", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path  string
		input map[string]any
	}{
		{"/inbounds", map[string]any{"preset": "sudoku_v2"}},
		{"/inbounds", map[string]any{"preset": "custom", "config": config, "port": "10443"}},
		{"/inbounds/validate", map[string]any{"config": config, "node_id": 1}},
	} {
		resp, body = h.do(http.MethodPost, base+tc.path, tc.input, csrf)
		if resp.StatusCode != 422 || !strings.Contains(string(body), "node_core_old") || !strings.Contains(string(body), "1.19.34") || !strings.Contains(string(body), "1.19.36") {
			t.Errorf("expected core refusal on %s: %d %s", tc.path, resp.StatusCode, body)
		}
	}
	resp, body = h.do(http.MethodPost, base+"/inbounds/validate", map[string]any{"config": "type: mieru\ntransport: TCP\n"}, csrf)
	var check api.CoreCompatibility
	if resp.StatusCode != http.StatusOK || json.Unmarshal(body, &check) != nil || check.Status != "ok" || check.MinimumNode != "1.19.16" || check.MinimumClient != "1.19.0" {
		t.Errorf("validation: %d %s", resp.StatusCode, body)
	}
}
