package nodesync

import (
	"testing"

	"mikan/internal/nodeapi"
	"mikan/internal/panel/store/db"
)

func TestGostRelaySync(t *testing.T) {
	s, _, st, _, _ := setup(t)
	ctx := t.Context()
	if err := st.Q.SaveNodeOutbound(ctx, db.SaveNodeOutboundParams{Kind: "gost-relay", NodeID: s.id, Config: `{"server":"relay.example.org","port":443,"ws":true,"password":"example"}`}); err != nil {
		t.Fatal(err)
	}
	before, err := s.desired(ctx)
	if err != nil || before.GostRelay != nil {
		t.Fatal("unused credentials", err)
	}
	ins, err := st.Q.ListNodeInbounds(ctx, s.id)
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range ins {
		if in.Enabled == 0 {
			continue
		}
		if err := st.Q.SetInboundExit(ctx, db.SetInboundExitParams{ID: in.ID, Outbound: "gost-relay"}); err != nil {
			t.Fatal(err)
		}
		s.m.SlotsChanged()
		after, err := s.desired(ctx)
		if err != nil || after.GostRelay == nil || after.GostRelay.Password != "example" || stateKey(before) == stateKey(after) {
			t.Fatal("sync", err)
		}
		for _, listener := range after.Inbounds {
			if listener.Name == in.Name && listener.Routed != nil && listener.Routed.Outbound == nodeapi.GostRelayKind && len(listener.TemplateJSON()) > 0 && len(listener.Config) == 0 {
				return
			}
		}
		t.Fatal("missing routed listener")
	}
	t.Fatal("no enabled inbound")
}

func TestTailscaleSync(t *testing.T) {
	s, _, st, _, _ := setup(t)
	ctx := t.Context()
	if err := st.Q.SaveNodeOutbound(ctx, db.SaveNodeOutboundParams{Kind: nodeapi.TailscaleKind, NodeID: s.id, Config: `{"hostname":"test","exit_node":"gateway","auth_key":"sample"}`}); err != nil {
		t.Fatal(err)
	}
	before, err := s.desired(ctx)
	if err != nil || before.Tailscale != nil {
		t.Fatal("unused credentials", err)
	}
	ins, err := st.Q.ListNodeInbounds(ctx, s.id)
	if err != nil {
		t.Fatal(err)
	}
	for _, in := range ins {
		if in.Enabled == 0 {
			continue
		}
		if err := st.Q.SetInboundExit(ctx, db.SetInboundExitParams{ID: in.ID, Outbound: nodeapi.TailscaleKind}); err != nil {
			t.Fatal(err)
		}
		s.m.SlotsChanged()
		after, err := s.desired(ctx)
		if err != nil || after.Tailscale == nil || after.Tailscale.AuthKey != "sample" || after.GostRelay != nil {
			t.Fatal("sync", err)
		}
		key := stateKey(after)
		after.Tailscale.AuthKey = "rotated"
		if key == stateKey(after) {
			t.Fatal("rotation must invalidate sync key")
		}
		return
	}
	t.Fatal("no enabled inbound")
}
