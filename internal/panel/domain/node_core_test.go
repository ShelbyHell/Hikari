package domain

import (
	"context"
	"errors"
	"testing"
	"time"

	"mikan/internal/nodeapi"
	"mikan/internal/panel/presets"
)

func TestReportedCore(t *testing.T) {
	for _, c := range []struct{ raw, want string }{
		{"mihomo v1.19.36", "1.19.36"}, {"mihomo 1.19.9", "1.19.9"}, {"mihomo/v2.0.0", "2.0.0"},
		{"v1.19.35", "1.19.35"}, {"", ""}, {"mihomo unknown", ""}, {"mihomo v1.19.36-rc1", ""},
		{"sing-box 1.19.36", ""}, {"mihomo v1.19", ""}, {"mihomo v1.19.9999999999999999999999", ""},
	} {
		if got := ReportedCore(c.raw).Version.Release(); got != c.want {
			t.Errorf("reported core %q: got %q, want %q", c.raw, got, c.want)
		}
	}
}

func TestInboundNodeCore(t *testing.T) {
	ctx := context.Background()
	now := time.Unix(1_800_000_000, 0)
	dry := &fakeDryRun{}
	st, s := inbounds(t, &now, dry)
	core := ReportedCore("mihomo v1.19.35")
	s.SetCoreLookup(func(id int64) NodeCore {
		if id != 1 {
			t.Fatalf("looked up node %d", id)
		}
		return core
	})
	config, err := presets.NewConfig("sudoku_v2", "")
	if err != nil {
		t.Fatal(err)
	}
	before, err := st.Q.ListInbounds(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range []NewInbound{
		{Preset: "naive"}, {Preset: "naive_quic"}, {Preset: "sudoku_v2"},
		{Preset: presets.Custom, Port: "24818", Config: config},
	} {
		var old *NodeCoreError
		if _, err := s.Create(ctx, in); !errors.As(err, &old) || old.Have != core.Version || old.Need.Release() != "1.19.36" {
			t.Errorf("%q: %v", in.Preset, err)
		}
	}
	if after, err := st.Q.ListInbounds(ctx); err != nil || len(after) != len(before) || len(dry.ports) != 0 {
		t.Fatalf("an incompatible listener was saved or tried: rows=%d ports=%v err=%v", len(after), dry.ports, err)
	}
	for _, c := range []NodeCore{ReportedCore("mihomo v1.19.36"), ReportedCore("mihomo v1.20.0"), {}, {Offline: true}} {
		core = c
		if c.Offline {
			dry.err = nodeapi.ErrUnavailable
		}
		if _, err := s.Create(ctx, NewInbound{Preset: "naive"}); err != nil {
			t.Errorf("core %+v: %v", c, err)
		}
	}
	if len(dry.ports) != 4 {
		t.Errorf("expected a dry run for each permitted listener: %v", dry.ports)
	}
}
