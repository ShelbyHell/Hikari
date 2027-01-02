package subs

import (
	"strings"
	"testing"

	"github.com/metacubex/mihomo/config"
	_ "github.com/metacubex/mihomo/hub/executor" // supplies config.temporaryUpdateGeneral to ParseRawConfig

	"mikan/internal/nodeapi"
)

func TestAdvancedProfileDNS(t *testing.T) {
	off := false
	p := profile(t, "")
	p.Routes.Tune = Tune{RealIP: true, IPv6: true}
	p.Routes.DNS = DNS{
		DNSOptions: nodeapi.DNSOptions{
			Direct: []string{"9.9.9.9"}, Fallback: []string{"tls://dns.google"},
			FallbackDomain: []string{"+.example.org"}, FallbackIPCIDR: []string{"192.0.2.0/24"},
			FallbackLazy: true, PreferH3: true, UseHosts: &off, UseSystemHosts: &off,
			CacheAlgorithm: "arc", CacheMaxSize: 512, IPv6Timeout: 250,
		},
		Default: []string{"https://1.1.1.1/dns-query"}, RespectRules: true, DirectFollowPolicy: true,
		ProxyPolicy:  []DNSPolicy{{Match: "+.example.com", Servers: []string{"8.8.8.8"}}},
		EnhancedMode: "fake-ip", FakeIPRange: "198.19.0.1/16", FakeIPRange6: "fd00:198:18::1/64",
		FakeIPTTL: 20, FakeIPDisableMapping: true, StoreFakeIP: true, FakeIPFilterMode: "rule",
		FakeIPFilter: []string{"DOMAIN-SUFFIX,lan,real-ip", "MATCH,fake-ip"},
	}
	if err := p.Routes.Check(nil); err != nil {
		t.Fatal(err)
	}
	_, raw := renderRouted(t, p, RoutingAll)
	rc, err := config.UnmarshalRawConfig(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !rc.Profile.StoreFakeIP || rc.DNS.FakeIPRange6 != p.Routes.DNS.FakeIPRange6 || !rc.DNS.RespectRules {
		t.Fatalf("missing DNS settings:\n%s", raw)
	}
	// Parse the generated DNS with the actual core without persisting a client cache
	// or opening the profile's proxies.
	rc.Profile.StoreFakeIP = false
	rc.Rule, rc.Proxy, rc.ProxyGroup = nil, nil, nil
	c, err := config.ParseRawConfig(rc)
	if err != nil {
		t.Fatalf("mihomo rejected DNS settings: %v\n%s", err, raw)
	}
	d := c.DNS
	if len(d.ProxyServerNameserver) == 0 || len(d.ProxyServerPolicy) != 1 || len(d.DirectNameServer) != 1 || !d.DirectFollowPolicy ||
		len(d.Fallback) != 1 || len(d.FallbackDomainFilter) != 1 || len(d.FallbackIPFilter) != 1 || !d.FallbackLazyQuery ||
		!d.PreferH3 || d.UseHosts || d.UseSystemHosts || d.CacheAlgorithm != "arc" || d.CacheMaxSize != 512 || d.IPv6Timeout != 250 ||
		d.FakeIPTTL != 20 || !d.FakeIPDisableMapping || d.FakeIPPool == nil || d.FakeIPRange.String() != "198.19.0.1/16" ||
		d.FakeIPSkipper == nil || !d.FakeIPSkipper.ShouldSkipped("printer.lan") || d.FakeIPSkipper.ShouldSkipped("example.org") {
		t.Fatalf("incorrect DNS settings:\n%s", raw)
	}
	p.Routes.Tune.IPv6 = false
	if c, _ := renderRouted(t, p, RoutingAll); c.DNS["fake-ip-range6"] != nil {
		t.Fatal("IPv6 range emitted while IPv6 is disabled")
	}
	for _, mode := range []string{"normal", "redir-host"} {
		p.Routes.DNS.EnhancedMode = mode
		cfg, raw := renderRouted(t, p, RoutingAll)
		if cfg.DNS["enhanced-mode"] != mode || strings.Contains(string(raw), "fake-ip") {
			t.Fatalf("fake-ip options leaked into %s:\n%s", mode, raw)
		}
	}
	p.App.Family = FamilyStash
	cfg, _ := renderRouted(t, p, RoutingAll)
	if cfg.DNS["enhanced-mode"] != "redir-host" || cfg.DNS["fallback"] != nil || cfg.DNS["respect-rules"] != nil {
		t.Fatal("advanced options leaked into Stash")
	}
}

func TestProfileDNSValidation(t *testing.T) {
	for _, d := range []DNS{
		{EnhancedMode: "invalid"}, {FakeIPRange: "198.18.0.1/30"}, {FakeIPRange: "fd00::/64"},
		{FakeIPRange6: "198.18.0.1/16"}, {FakeIPRange6: "fd00::/126"}, {FakeIPTTL: -1},
		{FakeIPFilterMode: "whitelist"}, {FakeIPFilterMode: "rule"},
		{FakeIPFilter: []string{"+..invalid"}}, {FakeIPFilter: []string{"a*b.invalid"}},
		{FakeIPFilterMode: "rule", FakeIPFilter: []string{"MATCH,DIRECT"}},
		{FakeIPFilterMode: "rule", FakeIPFilter: []string{"IP-CIDR,192.0.2.0/24,fake-ip"}},
		{Default: []string{"https://dns.google/dns-query"}}, {Default: []string{"dhcp://eth0"}},
		{ProxyPolicy: []DNSPolicy{{Match: "example.org"}}}, {Nameserver: []string{"tls://example.org:65536"}},
		{ProxyPolicy: []DNSPolicy{{Match: "+..example.org", Servers: []string{"1.1.1.1"}}}},
		{DNSOptions: nodeapi.DNSOptions{Direct: []string{"ftp://example.org"}}},
		{DNSOptions: nodeapi.DNSOptions{FallbackLazy: true}},
		{DNSOptions: nodeapi.DNSOptions{Fallback: []string{"9.9.9.9"}, FallbackIPCIDR: []string{"invalid"}}},
		{DNSOptions: nodeapi.DNSOptions{CacheMaxSize: 65537}}, {DNSOptions: nodeapi.DNSOptions{IPv6Timeout: -1}},
	} {
		if err := (Routes{DNS: d}).Check(nil); err == nil {
			t.Fatalf("accepted invalid DNS: %+v", d)
		}
	}
	for _, mode := range []string{"blacklist", "whitelist"} {
		d := DNS{Default: []string{"system", "tls://[2606:4700:4700::1111]"}, FakeIPFilterMode: mode, FakeIPFilter: []string{"*.lan", "+.local", "printer"}}
		if err := (Routes{DNS: d}).Check(nil); err != nil {
			t.Fatalf("%s: %v", mode, err)
		}
	}
}

func TestLegacyHTTP3DNS(t *testing.T) {
	const old = "h3://resolver.example.org/dns-query#PROXY"
	p := profile(t, "")
	p.Routes.DNS = DNS{Nameserver: []string{old}}
	if err := p.Routes.Check(nil); err != nil {
		t.Fatal(err)
	}
	_, raw := renderRouted(t, p, RoutingAll)
	rc, err := config.UnmarshalRawConfig(raw)
	if err != nil {
		t.Fatal(err)
	}
	rc.Rule, rc.Proxy, rc.ProxyGroup = nil, nil, nil
	c, err := config.ParseRawConfig(rc)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.DNS.NameServer) != 1 || c.DNS.NameServer[0].Params["h3"] != "true" || c.DNS.NameServer[0].ProxyName != "PROXY" {
		t.Fatal("missing h3 or proxy in parsed resolver")
	}
	if p.Routes.DNS.Nameserver[0] != old {
		t.Fatal("render changed admin settings")
	}
}
