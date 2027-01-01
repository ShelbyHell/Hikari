package subs

import (
	"errors"
	"strings"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"

	"mikan/internal/panel/store/db"
	"mikan/internal/panel/tlscert"
)

func TestNaivePinnedSubscription(t *testing.T) {
	dir := t.TempDir()
	cert, err := tlscert.LoadOrCreateSelfSigned(dir, "proxy.example", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	public, _, pin, err := tlscert.PEM(dir)
	if err != nil {
		t.Fatal(err)
	}
	ep := Endpoint{Host: "203.0.113.2", SNI: "proxy.example", PinSHA256: pin, PinnedLeaf: cert.Leaf}
	prof := Profile{
		Slot:     db.Slot{Name: "s1", Secret: "x"},
		Nodes:    []Node{{ID: 1, Endpoint: ep}},
		Inbounds: []db.Inbound{{ID: 1, NodeID: 1, Name: "naive", Preset: "naive", Port: "10443", Config: "type: naive\n"}},
	}
	raw, err := Mihomo(prof, Groups{}, RoutingAll)
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct{ Proxies []map[string]any }
	if err := yaml.Unmarshal(raw, &cfg); err != nil || len(cfg.Proxies) != 1 {
		t.Fatalf("Naive YAML: %v, got %d proxies", err, len(cfg.Proxies))
	}
	m := cfg.Proxies[0]
	if m["ca"] != public || m["fingerprint"] != nil || m["skip-cert-verify"] != nil || strings.Contains(string(raw), "PRIVATE KEY") {
		t.Fatal("expected only the public certificate as the Naive trust anchor")
	}
	issued := *cert.Leaf
	issued.RawIssuer = []byte("private CA")
	for _, bad := range []Endpoint{
		{Host: ep.Host, SNI: ep.SNI, PinSHA256: pin},
		{Host: ep.Host, SNI: ep.SNI, PinSHA256: pin, PinnedLeaf: &issued},
		{Host: ep.Host, SNI: ep.SNI, PinSHA256: "old", PinnedLeaf: cert.Leaf},
		{Host: ep.Host, SNI: "other.example", PinSHA256: pin, PinnedLeaf: cert.Leaf},
	} {
		prof.Nodes[0].Endpoint = bad
		if _, err := Mihomo(prof, Groups{}, RoutingAll); !errors.Is(err, ErrNoProxies) {
			t.Fatalf("must omit unusable Naive certificate, got %v", err)
		}
	}
}
