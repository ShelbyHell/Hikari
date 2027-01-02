package node

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"

	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/hub/executor"

	"mikan/internal/nodeapi"
	"mikan/internal/proto"
)

func gostState() nodeapi.DesiredState {
	st := warpState()
	st.Warp = nil
	in := &st.Inbounds[0]
	in.Routed = &nodeapi.RoutedInbound{Outbound: nodeapi.GostRelayKind, Config: in.Config}
	in.Config = nil
	st.GostRelay = &nodeapi.GostRelay{
		GostOptions: nodeapi.GostOptions{Server: "relay.example.org", Port: 443, WS: true, Path: "/edge", Host: "ws.example.org", TLS: true, SNI: "relay.example.org", Mux: true, UDP: true},
		Password:    "example-password", Headers: map[string]string{"X-Region": "west"},
	}
	return st
}

func TestGostRelayRouting(t *testing.T) {
	st := gostState()
	cert := proto.Cert{CertPath: "/tmp/c.pem", KeyPath: "/tmp/k.pem"}
	raw, rejected, err := buildConfig(st, cert, false)
	if err != nil || len(rejected) > 0 {
		t.Fatalf("render: %v %v", err, rejected)
	}
	cfg, err := executor.ParseWithBytes(raw)
	if err != nil {
		t.Fatal(err)
	}
	p := cfg.Proxies[gostProxy]
	if p == nil || p.Type() != C.GostRelay || !p.SupportUDP() {
		t.Fatalf("adapter %v", p)
	}
	r := rules(st, false)
	i := slices.Index(r, "IN-NAME,in-anytls,"+gostProxy)
	if i <= slices.Index(r, "DST-PORT,25,REJECT") || i >= slices.Index(r, "MATCH,DIRECT") {
		t.Fatal(r)
	}
	before := routesKey(st, false)
	st.GostRelay.Password = "changed"
	if before == routesKey(st, false) {
		t.Fatal("rotation must reload proxy")
	}
	st.GostRelay = nil
	_, rejected, err = buildConfig(st, cert, false)
	if err != nil || len(rejected) != 1 || !slices.Contains(rules(st, false), "IN-NAME,in-anytls,REJECT") {
		t.Fatalf("missing upstream: %v %v", err, rejected)
	}

	// A node predating Routed sees neither a usable template nor a preset.
	wire, _ := json.Marshal(st.Inbounds[0])
	var legacy struct {
		Config   json.RawMessage
		Preset   string
		Settings json.RawMessage
	}
	if err := json.Unmarshal(wire, &legacy); err != nil || len(legacy.Config) > 0 {
		t.Fatal("legacy template exposed")
	}
	if _, err := proto.FromPreset(legacy.Preset, legacy.Settings); err == nil {
		t.Fatal("legacy fallback")
	}
}

func TestGostRelayWebSocket(t *testing.T) {
	// A local HTTP server records the real mihomo upgrade attempt. No GOST
	// service, external connection or credentials are needed.
	got := make(chan *http.Request, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case got <- r:
		default:
		}
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()
	addr := srv.Listener.Addr().(*net.TCPAddr)
	st := gostState()
	g := st.GostRelay
	g.Server, g.Port, g.TLS, g.SNI, g.Mux = addr.IP.String(), addr.Port, false, "", false
	raw, _, err := buildConfig(st, proto.Cert{CertPath: "/tmp/c.pem", KeyPath: "/tmp/k.pem"}, false)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := executor.ParseWithBytes(raw)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	c, err := cfg.Proxies[gostProxy].DialContext(ctx, &C.Metadata{NetWork: C.TCP, DstIP: netip.MustParseAddr("192.0.2.1"), DstPort: 443})
	if err == nil {
		c.Close()
		t.Fatal("expected refused upgrade")
	}
	select {
	case req := <-got:
		if req.URL.Path != "/edge" || req.Host != "ws.example.org" || req.Header.Get("X-Region") != "west" || !strings.EqualFold(req.Header.Get("Upgrade"), "websocket") {
			t.Fatalf("upgrade: %s %s %v", req.URL.Path, req.Host, req.Header)
		}
	default:
		t.Fatalf("no upgrade: %v", err)
	}
}

func TestTailscaleRouting(t *testing.T) {
	if slices.Contains(supportedUpstreams(), nodeapi.TailscaleKind) != tailscaleSupported {
		t.Fatal("incorrect capability")
	}
	st := gostState()
	st.GostRelay = nil
	st.Inbounds[0].Routed.Outbound = nodeapi.TailscaleKind
	st.Tailscale = &nodeapi.Tailscale{
		TailscaleOptions: nodeapi.TailscaleOptions{Hostname: "hikari-1", ExitNode: "gateway", UDP: true},
		AuthKey:          "example", StateID: "0123456789abcdef0123456789abcdef",
	}
	cert := proto.Cert{CertPath: "/tmp/c.pem", KeyPath: "/tmp/k.pem"}
	raw, rejected, err := buildConfig(st, cert, false)
	if err != nil {
		t.Fatal(err)
	}
	if !tailscaleSupported {
		if len(rejected) != 1 || !slices.Contains(rules(st, false), "IN-NAME,in-anytls,REJECT") || strings.Contains(string(raw), "auth-key") {
			t.Fatal("unsupported build must reject the listener and omit the profile")
		}
		return
	}
	if len(rejected) != 0 || !slices.Contains(rules(st, false), "IN-NAME,in-anytls,TAILSCALE") {
		t.Fatal("missing tailscale route")
	}
	var ts tailscaleRuntime
	cfg, changed, err := ts.parse(raw)
	if err != nil || !changed || cfg.Proxies[tailscaleProxy] == nil || cfg.Proxies[tailscaleProxy].Type() != C.Tailscale {
		t.Fatal("tailscale adapter", err)
	}
	defer ts.proxy.Close()
	st.Tailscale.StateID = "../invalid"
	if _, _, err := buildConfig(st, cert, false); err == nil {
		t.Fatal("unsafe state directory")
	}
}
