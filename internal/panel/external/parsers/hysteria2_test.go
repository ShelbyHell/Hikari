package parsers

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestHysteria2Links(t *testing.T) {
	for _, tc := range []struct {
		address, host string
		port          int
		ports         string
	}{
		{"[2001:db8::1]:443", "2001:db8::1", 443, ""},
		{"[2001:db8::1]:5000-6000", "2001:db8::1", 5000, "5000-6000"},
		{"[fe80::1%25eth0]:443,5000-6000", "fe80::1%eth0", 443, "443,5000-6000"},
		{"[2001:db8::2]", "2001:db8::2", 443, ""},
		{"edge-1.example.com:8443,443", "edge-1.example.com", 8443, "8443,443"},
		{"192.0.2.1:1-2,65535", "192.0.2.1", 1, "1-2,65535"},
	} {
		t.Run(tc.address, func(t *testing.T) {
			link := "hy2://user:p%40ss+%252F@" + tc.address + "/?sni=edge-2.example.com&insecure=1&alpn=h3,h4#My%20server"
			servers, err := ParseSubscription([]byte(link), "")
			if err != nil || len(servers) != 1 {
				t.Fatalf("servers = %v, error = %v", servers, err)
			}
			s := servers[0]
			m := s.Mihomo
			ports, _ := m["ports"].(string)
			if s.Link != link || s.Name != "My server" || m["server"] != tc.host || m["port"] != tc.port || ports != tc.ports {
				t.Errorf("bad endpoint: %+v", s)
			}
			if m["password"] != "user:p@ss+%2F" || m["sni"] != "edge-2.example.com" || m["skip-cert-verify"] != true {
				t.Errorf("lost link options: %v", m)
			}
		})
	}
}

func TestHysteria2Mport(t *testing.T) {
	pin := strings.Repeat("ab", 32)
	link := "hysteria2://a%2Fb@[2001:db8::a]:8443/?mport=8443%2C9000-9100&obfs=salamander&obfs-password=x%2By&pinSHA256=" + pin
	body := base64.StdEncoding.EncodeToString([]byte(link))
	servers, err := ParseSubscription([]byte(body), "")
	if err != nil || len(servers) != 1 {
		t.Fatalf("servers = %v, error = %v", servers, err)
	}
	s := servers[0]
	m := s.Mihomo
	if s.Name != "[2001:db8::a]:8443" || s.Link != link || m["password"] != "a/b" ||
		m["port"] != 8443 || m["ports"] != "8443,9000-9100" || m["fingerprint"] != pin ||
		m["obfs"] != "salamander" || m["obfs-password"] != "x+y" {
		t.Fatalf("import: %+v", s)
	}
}

func TestHysteria2InvalidLinks(t *testing.T) {
	for _, address := range []string{
		"2001:db8::1:443,5000-6000", "[invalid]:443", "[2001:db8::1:443", ":443", "host:",
		"host:0", "host:65536", "host:443,0", "host:1-65536", "host:443,100-10", "host:443-",
		"host:,443", "host:443,,444", "host:443,garbage", "host:443-444-445", "host:443?mport=0-1",
		"host:443?obfs=salamander", "host:443?insecure=1&pinSHA256=bad",
		"host:" + strings.Repeat("443,", 28) + "443",
	} {
		if _, ok := shareLink("hy2://test@" + address); ok {
			t.Errorf("accepted invalid endpoint %q", address)
		}
	}
}

func TestHysteria2MixedLinks(t *testing.T) {
	const good = "hy2://test@[2001:db8::1]:8080,8443-8444?mport=443#IPv6"
	servers, err := ParseSubscription([]byte("hysteria2://test@host:443,99999#Invalid\n"+good), "")
	if err != nil || len(servers) != 1 || servers[0].Link != good || servers[0].Mihomo["ports"] != "8080,8443-8444" {
		t.Fatalf("servers = %v, error = %v", servers, err)
	}
}

func TestHysteria2ClashPorts(t *testing.T) {
	body := []byte(`proxies:
  - {name: Invalid, type: hysteria2, server: edge.example.com, port: 443, ports: '443,90000', password: test}
  - {name: IPv6, type: hysteria2, server: '[2001:db8::a]', ports: '5000-6000/8443', password: test}
  - {name: Other, type: trojan, server: edge.example.com, port: 443, password: test}
`)
	servers, err := ParseSubscription(body, "")
	if err != nil || len(servers) != 2 || servers[0].Name != "IPv6" || servers[1].Name != "Other" {
		t.Fatalf("servers = %v, error = %v", servers, err)
	}
	m := servers[0].Mihomo
	if m["server"] != "2001:db8::a" || m["port"] != 5000 || m["ports"] != "5000-6000,8443" {
		t.Fatalf("endpoint: %v", m)
	}
}
