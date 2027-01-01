package subs

import (
	"net/url"
	"slices"
	"strings"
	"testing"
)

func TestInboundOrderAcrossNodes(t *testing.T) {
	p := profile(t, "")
	p.Nodes = append(p.Nodes, Node{ID: 2, Endpoint: Endpoint{Host: "203.0.113.8"}})
	for i, name := range []string{"A", "B", "C", "D"} {
		p.Inbounds[i].ID = int64(i + 1)
		p.Inbounds[i].DisplayName = name
		p.Inbounds[i].NodeID = int64(i%2 + 1)
	}
	// 7 is absent from this profile, 3 was created after the order was saved.
	p.InboundOrder = []int64{2, 7, 1, 4}
	p.External = []ExternalServer{{Name: "Feed", Group: "Remote", Link: "socks5://203.0.113.9:1080#Feed",
		Mihomo: map[string]any{"type": "socks5", "server": "203.0.113.9", "port": 1080}}}
	want := []string{"B", "A", "D", "C", "Feed"}
	links, err := URIs(p)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, line := range strings.Split(links, "\n") {
		link, err := url.Parse(line)
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, link.Fragment)
	}
	if !slices.Equal(names, want) {
		t.Fatalf("links: %v", names)
	}
	raw, err := Mihomo(p, Groups{}, RoutingAll)
	if err != nil {
		t.Fatal(err)
	}
	cfg := readProfile(t, raw)
	if !slices.Equal(cfg.Groups[1].Proxies, want) {
		t.Fatalf("auto: %v", cfg.Groups[1])
	}
	for i, proxy := range cfg.Proxies {
		if proxy["name"] != want[i] {
			t.Fatalf("proxy %d: %v", i, proxy["name"])
		}
	}
	raw, err = Template(p, "proxy-groups:\n  - {name: Pick, type: select, proxies: [DIRECT], include-all-proxies: true}\n  - {name: Two, type: select, mikan: {nodes: [2]}}\nrules: [\"MATCH,Pick\"]")
	if err != nil {
		t.Fatal(err)
	}
	cfg = readProfile(t, raw)
	if !slices.Equal(cfg.Groups[0].Proxies, append([]string{"DIRECT"}, want...)) || !slices.Equal(cfg.Groups[1].Proxies, []string{"B", "D"}) {
		t.Fatalf("template: %+v", cfg.Groups)
	}
}
