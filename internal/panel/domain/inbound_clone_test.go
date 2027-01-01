package domain

import (
	"crypto/x509"
	"errors"
	"testing"
	"time"

	"mikan/internal/nodeapi"
	"mikan/internal/nodetls"
)

func TestCloneInboundPortsAndBindings(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	dry := &fakeDryRun{}
	st, s := inbounds(t, &now, dry)
	ctx := t.Context()
	panel, _ := nodetls.Generate("mikan-panel", x509.ExtKeyUsageClientAuth, now)
	n, _, err := AddNode(ctx, st, panel, NodeInput{Name: "B", Host: "198.51.100.20", APIPort: 40000}, now)
	if err != nil {
		t.Fatal(err)
	}
	s.SetHostLookup(func(id int64) *nodeapi.HostPorts {
		if id == n.ID {
			return &nodeapi.HostPorts{UDP: []int{2053, 7443, 21001}}
		}
		return nil
	})
	in, err := s.Create(ctx, NewInbound{Preset: "sudoku_v2"})
	if err != nil {
		t.Fatal(err)
	}
	_, in, err = s.Update(ctx, in.ID, InboundPatch{Listen: ptr("127.0.0.1"), DisplayName: ptr("private"), Outbound: ptr("warp")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Clone(ctx, in.ID, n.ID, "7443", true); !errors.Is(err, ErrClonePort) {
		t.Fatalf("explicit port conflicts with UDP: %v", err)
	}
	got, err := s.Clone(ctx, in.ID, n.ID, "", true)
	if err != nil {
		t.Fatal(err)
	}
	if got.Port != "2083" || got.Enabled == 0 || got.DisplayName != "" || got.Listen != "" || got.Outbound != "direct" || got.PoolID.Valid || got.ExitNodeID.Valid {
		t.Fatalf("unexpected binding %s, %s, %s", got.Port, got.Listen, got.Outbound)
	}
	if dry.ports[len(dry.ports)-1] != got.Port {
		t.Fatal("the copy skipped validation on its selected port")
	}
	hy := find(t, s, 1, "hysteria2")
	_, hy, err = s.Update(ctx, hy.ID, InboundPatch{Port: ptr("21000-21002")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Clone(ctx, hy.ID, n.ID, "", true); !errors.Is(err, ErrClonePort) {
		t.Fatalf("must keep hopping on an occupied range: %v", err)
	}
	if got, err = s.Clone(ctx, hy.ID, n.ID, "21003-21005", true); err != nil || got.Port != "21003-21005" {
		t.Fatalf("copy to a free range: %s %v", got.Port, err)
	}
	dry.err = &nodeapi.Error{Code: "invalid_config", Message: "refused"}
	if _, err := s.Clone(ctx, in.ID, n.ID, "23000", true); !errors.Is(err, dry.err) {
		t.Fatalf("node refusal lost: %v", err)
	}
}
