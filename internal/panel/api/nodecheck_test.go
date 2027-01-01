package api

import (
	"slices"
	"testing"
	"time"

	"mikan/internal/panel/domain"
	"mikan/internal/panel/store/db"
	"mikan/internal/panel/store/storetest"
)

func TestNodeCheckDualPorts(t *testing.T) {
	ctx := t.Context()
	st, err := storetest.Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := domain.Seed(ctx, st, time.Now()); err != nil {
		t.Fatal(err)
	}
	for mode, port := range map[string]string{"on": "7443", "force": "7444", "off": "7445"} {
		_, err := st.Q.CreateInbound(ctx, db.CreateInboundParams{NodeID: 1, Name: mode, Preset: "sudoku_v2", Port: port,
			Config: "type: sudoku-v2\nudp-mode: " + mode + "\n"})
		if err != nil {
			t.Fatal(err)
		}
	}
	h := &handlers{d: Deps{Store: st}}
	ports := h.tcpPorts(ctx, 1)
	if !slices.Contains(ports, tcpPort{"on", 7443}) || !slices.Contains(ports, tcpPort{"off", 7445}) || slices.Contains(ports, tcpPort{"force", 7444}) {
		t.Fatalf("unexpected node TCP checks: %v", ports)
	}
}
