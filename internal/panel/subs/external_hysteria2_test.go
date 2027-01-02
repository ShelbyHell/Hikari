package subs

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/metacubex/mihomo/adapter"
	"github.com/metacubex/mihomo/config"

	"mikan/internal/panel/external"
	"mikan/internal/panel/external/parsers"
)

func TestExternalHysteria2Profiles(t *testing.T) {
	const link = "hysteria2://user:p%40ss@[2001:db8::1]:443,5000-6000/?sni=edge.example.com&alpn=h3&obfs=salamander&obfs-password=a%2Bb#Remote"
	servers, err := parsers.ParseSubscription([]byte(link), "")
	if err != nil {
		t.Fatal(err)
	}
	p := Profile{App: DetectApp("mihomo/1.19.36")}
	for _, row := range external.Rows(1, servers) {
		var m map[string]any
		if err := json.Unmarshal([]byte(row.Mihomo), &m); err != nil {
			t.Fatal(err)
		}
		p.External = append(p.External, ExternalServer{Group: "Feed", Name: row.Name, Link: row.Link, Mihomo: m})
	}
	raw, err := Mihomo(p, Groups{}, RoutingAll)
	if err != nil {
		t.Fatal(err)
	}
	rc, err := config.UnmarshalRawConfig(raw)
	if err != nil || len(rc.Proxy) != 1 {
		t.Fatalf("invalid profile: %v\n%s", err, raw)
	}
	m := rc.Proxy[0]
	out, err := adapter.ParseProxy(m)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	if out.Addr() != "[2001:db8::1]:443" || m["ports"] != "443,5000-6000" ||
		m["password"] != "user:p@ss" || m["obfs-password"] != "a+b" {
		t.Errorf("mihomo proxy: %v", m)
	}

	lists(t)
	sb := outbound(renderSingBox(t, p, RoutingAll, ""), "Remote")
	if sb["server"] != "2001:db8::1" || sb["server_port"] != nil ||
		!reflect.DeepEqual(sb["server_ports"], []any{"443:443", "5000:6000"}) ||
		!reflect.DeepEqual(anyMap(sb["tls"])["alpn"], []any{"h3"}) {
		t.Errorf("sing-box outbound: %v", sb)
	}
	p.App = DetectApp("Happ/3")
	if got, err := URIs(p); err != nil || got != link {
		t.Errorf("share link = %q, error = %v", got, err)
	}
}

func TestExternalHysteria2Gecko(t *testing.T) {
	p := Profile{External: []ExternalServer{
		{Name: "normal", Mihomo: map[string]any{"type": "hysteria2"}},
		{Name: "gecko", Mihomo: map[string]any{"type": "hysteria2", "obfs": "gecko"}},
	}}
	for ua, want := range map[string]int{"mihomo/1.19.25": 1, "mihomo/1.19.26": 2, "Happ/3": 1} {
		p.App = DetectApp(ua)
		got, err := build(p)
		if err != nil || len(got) != want || got[0].name != "normal" {
			t.Errorf("%s: proxies = %v, error = %v", ua, got, err)
		}
	}
}
