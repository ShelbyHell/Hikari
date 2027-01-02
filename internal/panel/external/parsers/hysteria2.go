package parsers

import (
	"encoding/hex"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"strconv"
	"strings"

	"mikan/internal/nodeapi"
	"mikan/internal/proto"
)

func hysteria2Link(link string) (Server, bool) {
	// net/url only accepts one numeric port. Remove the port specification
	// from the authority before parsing, leaving the userinfo and tail intact.
	_, rest, ok := strings.Cut(link, "://")
	if !ok {
		return Server{}, false
	}
	end := len(link)
	if i := strings.IndexAny(rest, "/?#"); i >= 0 {
		end = len(link) - len(rest[i:])
		rest = rest[:i]
	}
	addr := rest[strings.LastIndexByte(rest, '@')+1:]
	raw, port := link, "443"
	if strings.Contains(addr, ":") && !strings.HasSuffix(addr, "]") {
		_, spec, err := net.SplitHostPort(addr)
		if err != nil || spec == "" {
			return Server{}, false
		}
		port = spec
		raw = link[:end-len(spec)-1] + link[end:]
	}
	u, err := url.Parse(raw)
	if err != nil || u.User == nil || u.User.Username() == "" {
		return Server{}, false
	}
	auth := u.User.Username()
	if pw, ok := u.User.Password(); ok {
		auth += ":" + pw
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return Server{}, false
	}
	m := map[string]any{"type": "hysteria2", "server": u.Host, "port": port, "password": auth}
	// Hikari's links keep the base port in the authority and use mport
	// for hopping. An inline list already describes all the ports.
	if q.Has("mport") {
		m["ports"] = q.Get("mport")
	}
	if !hysteria2Endpoint(m) {
		return Server{}, false
	}
	name := nameOf(u, net.JoinHostPort(m["server"].(string), strconv.Itoa(m["port"].(int))))
	m["name"] = name
	applyQueryTLS(m, q)
	if insecure, _ := strconv.ParseBool(q.Get("insecure")); insecure {
		m["skip-cert-verify"] = true
	}
	if obfs := q.Get("obfs"); obfs != "" {
		if (obfs != proto.ObfsSalamander && obfs != proto.ObfsGecko) || q.Get("obfs-password") == "" {
			return Server{}, false
		}
		m["obfs"], m["obfs-password"] = obfs, q.Get("obfs-password")
	}
	if pin := q.Get("pinSHA256"); pin != "" {
		if b, err := hex.DecodeString(strings.ReplaceAll(pin, ":", "")); err != nil || len(b) != 32 {
			return Server{}, false
		}
		m["fingerprint"] = pin
	}
	if alpn := q.Get("alpn"); alpn != "" {
		m["alpn"] = strings.Split(alpn, ",")
	}
	for _, k := range []string{"up", "down"} {
		if v := q.Get(k); v != "" {
			m[k] = v
		}
	}
	return Server{Name: name, Link: link, Enabled: true, Mihomo: m}, true
}

// hysteria2Endpoint normalizes both share links and Clash feeds. mihomo accepts
// ports without a port. Give clients that need a single port the first one.
func hysteria2Endpoint(m map[string]any) bool {
	host, _ := m["server"].(string)
	if host == "" {
		return false
	}
	if strings.ContainsAny(host, ":[]") {
		if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
			host = host[1 : len(host)-1]
		}
		ip, err := netip.ParseAddr(host)
		if err != nil || !ip.Is6() {
			return false
		}
		m["server"] = host
	}
	port, ports := "", ""
	if m["port"] != nil {
		port = fmt.Sprint(m["port"])
	}
	if strings.ContainsAny(port, ",-") {
		ports, port = port, ""
	} else if m["ports"] != nil {
		ports = strings.ReplaceAll(fmt.Sprint(m["ports"]), "/", ",")
	}
	if ports != "" {
		// mihomo's NewUnsignedRanges accepts up to 28 entries.
		if strings.Count(ports, ",") >= 28 {
			return false
		}
		parts := strings.Split(ports, ",")
		for i, part := range parts {
			p, ok := nodeapi.CanonPorts(part)
			if !ok {
				return false
			}
			parts[i] = p
		}
		m["ports"] = strings.Join(parts, ",")
		if port == "" {
			port, _, _ = strings.Cut(parts[0], "-")
		}
	}
	n, err := strconv.ParseUint(port, 10, 16)
	if err != nil || n == 0 {
		return false
	}
	m["port"] = int(n)
	return true
}
