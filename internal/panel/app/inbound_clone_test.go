package app

import (
	"crypto/x509"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"mikan/internal/nodetls"
	"mikan/internal/panel/domain"
	"mikan/internal/panel/store/db"
)

func TestCloneInboundHTTP(t *testing.T) {
	h := newHarness(t)
	ctx := t.Context()
	if err := domain.Seed(ctx, h.st, h.now); err != nil {
		t.Fatal(err)
	}
	panel, _ := nodetls.Generate("mikan-panel", x509.ExtKeyUsageClientAuth, time.Now())
	n, _, err := domain.AddNode(ctx, h.st, panel, domain.NodeInput{Name: "B", Host: "198.51.100.20", APIPort: 40000}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if resp, _ := h.login(password, ""); resp.StatusCode != http.StatusOK {
		t.Fatal("login")
	}
	s := domain.NewInbounds(h.st, nil, time.Now)
	src, err := s.Find(ctx, 1, "hysteria2")
	if err != nil {
		t.Fatal(err)
	}
	path := "/" + adminPath + "/api/v1/inbounds/" + strconv.FormatInt(src.ID, 10) + "/clone"
	csrf := map[string]string{"X-CSRF-Token": h.csrf}
	for _, tc := range []struct {
		node   int64
		port   string
		status int
	}{
		{1, "4242", 422}, {999, "4242", 422}, {n.ID, "443", 409}, {n.ID, "65536", 422},
	} {
		resp, body := h.do(http.MethodPost, path, map[string]any{"node_id": tc.node, "port": tc.port}, csrf)
		if resp.StatusCode != tc.status {
			t.Fatalf("clone expected %d, got %d %s", tc.status, resp.StatusCode, body)
		}
	}
	resp, body := h.do(http.MethodPost, path, map[string]any{"node_id": n.ID}, csrf)
	var out struct{ ID int64 }
	if resp.StatusCode != http.StatusCreated || json.Unmarshal(body, &out) != nil || strings.Contains(string(body), "config") || strings.Contains(string(body), "password") {
		t.Fatalf("clone response %d %s", resp.StatusCode, body)
	}
	copy, err := h.st.Q.GetInbound(ctx, out.ID)
	if err != nil || copy.NodeID != n.ID || copy.Config == src.Config || copy.Preset != src.Preset || copy.Port == src.Port || copy.Enabled != 0 {
		t.Fatalf("bad clone: %v", err)
	}
	if after, err := h.st.Q.GetInbound(ctx, src.ID); err != nil || after != src {
		t.Fatal("source changed")
	}
	entries, err := h.st.Q.ListAudit(ctx, db.ListAuditParams{BeforeID: 1 << 60, Lim: 1})
	if err != nil || len(entries) != 1 || entries[0].Action != "inbound.clone" {
		t.Fatalf("missing clone audit event: %v", err)
	}
	var details map[string]any
	if err := json.Unmarshal([]byte(entries[0].Details.String), &details); err != nil || len(details) != 5 ||
		details["source_id"] != float64(src.ID) || details["id"] != float64(copy.ID) || details["node_id"] != float64(n.ID) ||
		details["port"] != copy.Port || details["enabled"] != false {
		t.Fatal("audit must only contain identifiers, port and state")
	}
}
