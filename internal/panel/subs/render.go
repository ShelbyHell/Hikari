// Package subs renders subscriptions: share links for Xray/sing-box based clients and a
// mihomo profile for Clash-family clients.
package subs

import (
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"mikan/internal/panel/domain"
	"mikan/internal/panel/store/db"
	"mikan/internal/proto"
)

// Endpoint describes how clients reach one node.
type Endpoint struct {
	Host            string            // IP or domain the client connects to
	SNI             string            // TLS server name, empty for IP-only nodes
	PinSHA256       string            // hex SHA-256 of the node's self-signed certificate
	PinnedLeaf      *x509.Certificate // public certificate for Naive's trust store
	CertUnavailable bool              // TLS lookup failed, distinct from a trusted certificate with no pin
}

// Node is one server in the subscription.
type Node struct {
	ID int64
	// Name is the node's country group, e.g. "🇳🇱 Нидерланды"; with several nodes its
	// leading flag (or the whole name) prefixes proxy names.
	Name      string
	Endpoint  Endpoint
	SNIRouter bool
}

// ExternalServer is one server of an external subscription the admin attached to a tariff:
// the panel re-serves it under its own name. Group is the subscription's name (the Clash
// group its servers show in), Mihomo the mihomo proxy map the feed gave, Link the share
// link for Xray-family apps ("" when the feed gave none).
type ExternalServer struct {
	Group  string
	Name   string
	Link   string
	Mihomo map[string]any
}

// Groups are the proxy-group names Clash-family apps show; the admin can rename them.
type Groups struct {
	Main string // selector, "VPN" by default
	Auto string // url-test, "Авто" by default, "Auto" on a panel in English
}

// AliasGroup is the name Clash apps assume for the main group in the rules they inject
// themselves (Koala Clash per-app routing: "PROCESS-NAME,app.exe,PROXY").
const AliasGroup = "PROXY"

// Routing is how Clash-family apps split traffic between the tunnel and the direct path.
type Routing string

const (
	// RoutingRUDirect sends Russian sites and IPs past the tunnel by mihomo's own geodata
	// (MetaCubeX geosite category-ru and GeoIP ru): banks and state services refuse
	// foreign IPs, and the node does not carry traffic that needs no VPN.
	RoutingRUDirect Routing = "ru_direct"
	// RoutingAll sends everything but the LAN through the tunnel and needs no geodata.
	RoutingAll Routing = "all"
	// RoutingBlocked sends only what is blocked or slowed down in Russia through the
	// tunnel (blockedLists, and the services sent to it), the rest goes direct. Apps that
	// cannot take rule lists get RoutingRUDirect.
	RoutingBlocked Routing = "blocked"
	DefaultRouting         = RoutingRUDirect
)

// ParseRouting maps a stored setting to a mode; empty and unknown values get the default.
func ParseRouting(s string) Routing {
	if r := Routing(s); r == RoutingRUDirect || r == RoutingAll || r == RoutingBlocked {
		return r
	}
	return DefaultRouting
}

// geoxURL is the geodata Koala Clash ships (MetaCubeX meta-rules-dat, mihomo's own
// default). Apps without the files download them from here before the profile starts.
var geoxURL = map[string]string{
	"geoip":   "https://github.com/MetaCubeX/meta-rules-dat/releases/download/latest/geoip-lite.dat",
	"geosite": "https://github.com/MetaCubeX/meta-rules-dat/releases/download/latest/geosite.dat",
	"mmdb":    "https://github.com/MetaCubeX/meta-rules-dat/releases/download/latest/geoip.metadb",
	"asn":     "https://github.com/MetaCubeX/meta-rules-dat/releases/download/latest/GeoLite2-ASN.mmdb",
}

// WithDefaults fills in the names the admin left empty, in the panel's default language
// ("en", Russian otherwise).
func (g Groups) WithDefaults(lang string) Groups {
	if g.Main == "" {
		g.Main = "VPN"
	}
	if g.Auto == "" {
		g.Auto = "Авто"
		if lang == "en" {
			g.Auto = "Auto"
		}
	}
	return g
}

// reserved names are mihomo's built-in policies; a group or proxy with such a name
// breaks the profile.
var reserved = []string{"DIRECT", "REJECT", "REJECT-DROP", "PASS", "COMPATIBLE", "GLOBAL"}

// ValidName checks a group or proxy name the admin typed. Commas are refused because
// rules reference groups as "MATCH,<name>".
func ValidName(s string) error {
	switch {
	case s == "" || strings.TrimSpace(s) != s:
		return errors.New("name_blank")
	case utf8.RuneCountInString(s) > 48:
		return errors.New("name_too_long")
	case strings.ContainsAny(s, ",\"'\\"):
		return errors.New("name_bad_char")
	}
	for _, r := range s {
		if unicode.IsControl(r) {
			return errors.New("name_bad_char")
		}
	}
	for _, x := range reserved {
		if strings.EqualFold(s, x) {
			return errors.New("name_reserved")
		}
	}
	return nil
}

// ErrNoProxies: nothing of the profile is left for the app, or for any app.
var ErrNoProxies = errors.New("no proxies")

type Profile struct {
	// Skip, when set, hears of an inbound that is left out because it cannot be rendered
	// (a port that is no number, a template that no longer parses): one broken inbound must
	// not empty or fail the subscription of everyone.
	Skip         func(in db.Inbound, err error)
	Slot         db.Slot
	Inbounds     []db.Inbound // enabled and allowed for this user, in display order
	InboundOrder []int64      // optional order across nodes, before the external feeds
	Nodes        []Node       // enabled nodes in display order; inbounds of other nodes are skipped
	// External are the servers of the external subscriptions of the user's tariff, after
	// the panel's own; each carries the group (subscription) it belongs to.
	External []ExternalServer
	Direct   []string // hosts that bypass the tunnel: the panel and every node
	// Fingerprint is the panel's default uTLS profile (proto.ClientInput.Fingerprint).
	Fingerprint string
	// Rules are the admin's own Clash rules (ServedRules), before the built-in routing.
	Rules []string
	// Routes go after the admin's rules, for the apps that take rule lists (App); Lang
	// names the groups they add.
	Routes Routes
	App    App
	Lang   string
	Groups Groups
}

type proxy struct {
	name    string
	node    int64
	inbound int64  // 0 for external servers, otherwise the panel's inbound ID
	ext     string // the external subscription group, "" for the panel's own nodes
	uri     string
	yaml    map[string]any
}

// NodePrefix is what precedes proxy names of a node when a subscription has several:
// the flag a name starts with, or the whole name.
func NodePrefix(name string) string {
	rs := []rune(strings.TrimSpace(name))
	if len(rs) >= 2 && isRegional(rs[0]) && isRegional(rs[1]) {
		return string(rs[:2])
	}
	return string(rs)
}

func isRegional(r rune) bool { return r >= 0x1F1E6 && r <= 0x1F1FF }

// build assigns names node by node, then applies the subscription order to the eligible proxies.
func build(p Profile) ([]proxy, error) {
	var out []proxy
	used := map[string]bool{}
	slot := proto.Slot{Name: p.Slot.Name, UUID: p.Slot.Uuid, Secret: p.Slot.Secret}
	multi := len(p.Nodes) > 1
	windowSupported := p.App.Family == FamilyMihomo && p.App.Core.AtLeast(Version{1, 19, 35})
	for _, n := range p.Nodes {
		for _, in := range p.Inbounds {
			if in.NodeID != n.ID {
				continue
			}
			port, err := firstPort(in.Port)
			if err != nil {
				p.skip(in, err)
				continue
			}
			t, err := parseTemplate(in.Config)
			if err != nil {
				// Saved configs are validated; one broken inbound must not empty the subscription.
				p.skip(in, err)
				continue
			}
			if t.Type() == "naive" && n.Endpoint.CertUnavailable {
				p.skip(in, &proto.Error{Code: "naive_certificate", Field: "certificate"})
				continue
			}
			if n.SNIRouter && proto.SNI443(t) && proto.CanSNI443(t) {
				port = 443
			}
			base := domain.ProxyName(in)
			// A name the admin typed is used as is; preset names get the node's flag.
			if prefix := NodePrefix(n.Name); multi && in.DisplayName == "" && prefix != "" {
				base = prefix + " " + base
			}
			// mihomo refuses a profile with two proxies of the same name.
			name := base
			for i := 2; used[name]; i++ {
				name = base + " " + strconv.Itoa(i)
			}
			c, err := proto.ClientConfig(t, proto.ClientInput{Name: name, Host: n.Endpoint.Host, Port: port, PortSpec: in.Port,
				SNI: n.Endpoint.SNI, PinSHA256: n.Endpoint.PinSHA256, PinnedLeaf: n.Endpoint.PinnedLeaf, Fingerprint: p.Fingerprint, Slot: slot})
			if err != nil {
				p.skip(in, err)
				continue
			}
			// The receive window is optional. Older apps can still use the same inbound.
			if opts, ok := c.Mihomo["xhttp-opts"].(map[string]any); ok && !windowSupported {
				delete(opts, "max-receive-buffer-per-stream")
			}
			used[name] = true
			out = append(out, proxy{name: name, node: n.ID, inbound: in.ID, uri: c.URI, yaml: c.Mihomo})
		}
	}
	domain.SortForSubscription(out, p.InboundOrder, func(x proxy) int64 { return x.inbound })
	// The external subscriptions of the tariff come after the panel's own, each in the
	// group of its subscription.
	for _, es := range p.External {
		if es.Mihomo == nil {
			continue
		}
		// External feeds already use mihomo's wire format. An older core would
		// interpret the user's private Sudoku v2 key as a shared v1 key.
		typ, _ := es.Mihomo["type"].(string)
		if key, _ := es.Mihomo["server-key"].(string); typ == "sudoku" && key != "" {
			typ = "sudoku-v2"
		}
		if (typ == "naive" || typ == "sudoku-v2") && !p.App.Supports(proto.Needs{Type: typ}) {
			continue
		}
		if typ == "hysteria2" && es.Mihomo["obfs"] == proto.ObfsGecko && !p.App.Supports(proto.Needs{Type: typ, Gecko: true}) {
			continue
		}
		// External Snell proxies already use the outbound format. A YAML version
		// may arrive as a string or as a JSON number from the store.
		if es.Mihomo["type"] == "snell" && p.App.Family != "" {
			v, _ := strconv.Atoi(fmt.Sprint(es.Mihomo["version"]))
			key, _ := es.Mihomo["userkey"].(string)
			if !p.App.Supports(proto.Needs{Type: "snell", SnellVersion: v, SnellUserKey: key != ""}) {
				continue
			}
		}
		base := strings.TrimSpace(es.Name)
		if base == "" {
			base = es.Group
		}
		name := base
		for i := 2; used[name]; i++ {
			name = base + " " + strconv.Itoa(i)
		}
		used[name] = true
		yaml := es.Mihomo
		yaml["name"] = name
		out = append(out, proxy{name: name, ext: es.Group, uri: es.Link, yaml: yaml})
	}
	return out, nil
}

func (p Profile) skip(in db.Inbound, err error) {
	if p.Skip != nil {
		p.Skip(in, err)
	}
}

func firstPort(spec string) (int, error) {
	head, _, _ := strings.Cut(spec, ",")
	head, _, _ = strings.Cut(head, "-")
	p, err := strconv.Atoi(strings.TrimSpace(head))
	if err != nil || p <= 0 || p > 65535 {
		return 0, fmt.Errorf("bad port %q", spec)
	}
	return p, nil
}

// PolicyGroupURI renders an Xray policy-group (balancer) link for v2rayN, v2rayNG, Happ, v2RayTun.
func PolicyGroupURI(name string) string {
	raw, _ := json.Marshal(map[string]any{
		"IndexId":       "auto",
		"ConfigType":    101,
		"ConfigVersion": 4,
		"Remarks":       name,
		"ProtoExtraObj": map[string]any{
			"SubChildItems": "self",
			"Filter":        ".*",
			"MultipleLoad":  0,
		},
	})
	return "v2rayn://policygroup/" + base64.StdEncoding.EncodeToString(raw)
}

// URIs renders one share link per inbound, and an auto-choice group when groups are given.
func URIs(p Profile, groups ...Groups) (string, error) {
	ps, err := build(p)
	if err != nil {
		return "", err
	}
	lines := make([]string, 0, len(ps)+1)
	for _, x := range ps {
		if x.uri != "" { // the mihomo-only types have no share link
			lines = append(lines, x.uri)
		}
	}
	if len(lines) == 0 {
		return "", ErrNoProxies
	}
	var g Groups
	if len(groups) > 0 {
		g = groups[0]
	} else if p.Groups != (Groups{}) {
		g = p.Groups
	}
	if g != (Groups{}) || len(groups) > 0 {
		autoName := g.WithDefaults(p.Lang).Auto
		if autoName != "" {
			lines = append(lines, PolicyGroupURI(autoName))
		}
	}
	return strings.Join(lines, "\n"), nil
}

// Mihomo renders a complete client profile.
func Mihomo(p Profile, g Groups, r Routing) ([]byte, error) {
	cfg, _, err := mihomoConfig(p, g, r)
	if err != nil {
		return nil, err
	}
	return marshalYAML(cfg)
}

// mihomoConfig is the profile Mihomo renders, and the proxies in it.
func mihomoConfig(p Profile, g Groups, r Routing) (map[string]any, []proxy, error) {
	ps, err := build(p)
	if err != nil {
		return nil, nil, err
	}
	if len(ps) == 0 {
		// Groups with no proxies in them are a profile mihomo may refuse whole.
		return nil, nil, ErrNoProxies
	}
	return mihomoConfigOf(p, g, r, ps), ps, nil
}

// defaultNameservers are the DNS-over-HTTPS servers a profile resolves with, and the ones that
// resolve the proxy servers' own names.
var defaultNameservers = []string{"https://1.1.1.1/dns-query", "https://dns.google/dns-query"}

// mihomoConfigOf is the profile of ps.
func mihomoConfigOf(p Profile, g Groups, r Routing, ps []proxy) map[string]any {
	g = g.WithDefaults("")
	proxies := make([]map[string]any, len(ps))
	names := make([]string, len(ps))
	for i, x := range ps {
		proxies[i], names[i] = x.yaml, x.name
	}
	var countries []map[string]any
	if !p.Routes.Servers.NoCountries {
		countries = countryGroups(p.Nodes, ps, g, names)
	}
	extGroups := externalGroups(ps)
	selector := []string{g.Auto}
	for _, c := range countries {
		selector = append(selector, c["name"].(string))
	}
	for _, c := range extGroups {
		selector = append(selector, c["name"].(string))
	}
	auto := urlTest(g.Auto, names)
	if p.Routes.Servers.Auto == "fallback" {
		auto["type"] = "fallback" // the first that works in subscription order
		delete(auto, "tolerance")
	}
	groups := []map[string]any{
		{"name": g.Main, "type": "select", "proxies": append(selector, names...)},
		auto,
	}
	groups = append(groups, countries...)
	groups = append(groups, extGroups...)
	if n := p.Routes.Servers.Interval; n > 0 {
		for _, gr := range groups[1:] {
			gr["interval"] = n
		}
	}
	taken := map[string]bool{}
	for _, n := range append(append([]string{}, names...), g.Main, g.Auto, AliasGroup) {
		taken[strings.ToLower(n)] = true
	}
	for _, c := range countries {
		taken[strings.ToLower(c["name"].(string))] = true
	}
	for _, c := range extGroups {
		taken[strings.ToLower(c["name"].(string))] = true
	}
	if !p.routable() && r == RoutingBlocked {
		r = RoutingRUDirect
	}
	rt := p.route(g, ps, taken, r)
	groups = append(groups, rt.groups...)
	if g.Main != AliasGroup {
		groups = append(groups, map[string]any{"name": AliasGroup, "type": "select", "proxies": []string{g.Main}, "hidden": true})
	}
	tune := p.Routes.Tune
	dns := map[string]any{
		"enable": true, "ipv6": tune.IPv6, "enhanced-mode": "fake-ip", "fake-ip-range": "198.18.0.1/16",
		"default-nameserver": []string{"1.1.1.1", "8.8.8.8"},
		"nameserver":         slices.Clone(defaultNameservers),
	}
	// The panel and the nodes stay out of the tunnel whatever the admin's rules say.
	rules := append(directRules(p.Direct), "GEOIP,LAN,DIRECT,no-resolve")
	if tune.BlockQUIC {
		rules = append(rules, "AND,((NETWORK,UDP),(DST-PORT,443)),REJECT")
	}
	rules = append(rules, p.Rules...)
	rules = append(rules, rt.rules...)
	cfg := map[string]any{
		"mixed-port": 7890, "allow-lan": false, "mode": "rule", "log-level": "warning",
		// The node has no IPv6 on most VPS: with it on, apps first try IPv6 through the
		// tunnel and wait for the node's "network unreachable" before falling back.
		"ipv6": tune.IPv6, "unified-delay": true, "tcp-concurrent": true,
		"dns":          dns,
		"proxies":      proxies,
		"proxy-groups": groups,
	}
	if len(rt.providers) > 0 {
		cfg["rule-providers"] = rt.providers
	}
	if rt.geodata || r != RoutingAll {
		cfg["geodata-mode"], cfg["geox-url"] = false, geoxURL
	}
	if r == RoutingRUDirect {
		rules = append(rules, "GEOSITE,category-ru,DIRECT", "GEOIP,ru,DIRECT")
	}
	if r != RoutingAll {
		// GEOIP,ru makes the app resolve every domain itself. DoH straight from Russia
		// stalls under TSPU throttling, so it goes through the tunnel (the alias group has
		// a fixed name: "&" or "=" in a renamed group would break the "#group" suffix).
		// Russian domains resolve with Yandex DNS directly and keep working without the VPN.
		dns["nameserver"] = []string{"https://1.1.1.1/dns-query#" + AliasGroup, "https://8.8.8.8/dns-query#" + AliasGroup}
		dns["proxy-server-nameserver"] = slices.Clone(defaultNameservers)
		dns["nameserver-policy"] = map[string]any{"geosite:category-ru": []string{"77.88.8.8", "77.88.8.1"}}
	}
	p.Routes.DNS.apply(cfg, dns, tune, p.routable())
	if tune.Sniffer {
		cfg["sniffer"] = map[string]any{"enable": true, "parse-pure-ip": true,
			"sniff": map[string]any{"HTTP": map[string]any{"ports": []any{80, "8080-8880"}}, "TLS": map[string]any{"ports": []any{443, 8443}},
				"QUIC": map[string]any{"ports": []any{443, 8443}}}}
	}
	// mihomo skips a rule whose group can't carry UDP (XHTTP picked by hand or by url-test)
	// and sends what falls through to DIRECT: past the tunnel, from the real address. REJECT
	// makes such apps fall back to TCP instead. In the "blocked" mode the rest goes direct
	// by design; its tunnel rules get their own REJECT twins (blockedRules).
	last := []string{"MATCH," + g.Main, "MATCH,REJECT"}
	if r == RoutingBlocked {
		last = []string{"MATCH,DIRECT"}
	}
	cfg["rules"] = append(rules, last...)
	return cfg
}

func urlTest(name string, proxies []string) map[string]any {
	return map[string]any{"name": name, "type": "url-test", "proxies": proxies, "url": "https://www.gstatic.com/generate_204", "interval": 300, "tolerance": 50}
}

// countryGroups picks the fastest proxy of each node when there are several nodes. A
// node whose name would clash with another group or a proxy gets no group: the profile
// must load whatever the admin typed.
func countryGroups(nodes []Node, ps []proxy, g Groups, names []string) []map[string]any {
	if len(nodes) < 2 {
		return nil
	}
	taken := map[string]bool{strings.ToLower(g.Main): true, strings.ToLower(g.Auto): true, strings.ToLower(AliasGroup): true}
	for _, n := range names {
		taken[strings.ToLower(n)] = true
	}
	var out []map[string]any
	for _, n := range nodes {
		var own []string
		for _, x := range ps {
			if x.node == n.ID {
				own = append(own, x.name)
			}
		}
		key := strings.ToLower(n.Name)
		if len(own) == 0 || ValidName(n.Name) != nil || taken[key] {
			continue
		}
		taken[key] = true
		out = append(out, urlTest(n.Name, own))
	}
	return out
}

// externalGroups makes one url-test group per external subscription, named after it, so
// Clash-family apps show the re-served feeds apart from the panel's own nodes. A name the
// profile cannot use (mihomo reserved, or too odd) leaves its servers ungrouped.
func externalGroups(ps []proxy) []map[string]any {
	order := []string{}
	own := map[string][]string{}
	for _, x := range ps {
		if x.ext == "" {
			continue
		}
		if _, ok := own[x.ext]; !ok {
			order = append(order, x.ext)
		}
		own[x.ext] = append(own[x.ext], x.name)
	}
	var out []map[string]any
	for _, grp := range order {
		if ValidName(grp) != nil {
			continue
		}
		out = append(out, urlTest(grp, own[grp]))
	}
	return out
}

// directRules keep traffic to the server itself (panel, SSH, subscription updates) out
// of the tunnel: in TUN mode it would otherwise loop through the node and die with it.
func directRules(hosts []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, h := range hosts {
		if h == "" || seen[h] {
			continue
		}
		seen[h] = true
		switch ip, err := netip.ParseAddr(h); {
		case err != nil:
			out = append(out, "DOMAIN,"+h+",DIRECT")
		case ip.Is4():
			out = append(out, "IP-CIDR,"+ip.String()+"/32,DIRECT,no-resolve")
		default:
			out = append(out, "IP-CIDR6,"+ip.String()+"/128,DIRECT,no-resolve")
		}
	}
	return out
}
