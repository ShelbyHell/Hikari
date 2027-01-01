package proto

import "testing"

func TestNaiveNetworks(t *testing.T) {
	for _, tc := range []struct{ src, network, protocol string }{
		{"", "tcp", "https"},
		{"network: [tcp]", "tcp", "https"},
		{"network: [udp]\ncongestion-controller: bbr", "udp", "quic"},
	} {
		tpl := mustParse(t, "type: naive\n"+tc.src)
		if err := SetClientEndpoint(tpl, "203.0.113.2", 8443, "proxy.example"); err != nil {
			t.Fatal(err)
		}
		wire, err := FromJSON(tpl.JSON())
		if err != nil {
			t.Fatal(err)
		}
		if tpl.Network() != tc.network || wire.Network() != tc.network || !tpl.NodeCert() ||
			Shared(tpl.Type()) || UsesFingerprint(tpl) || NeedsOf(tpl) != (Needs{Type: "naive"}) {
			t.Fatalf("unexpected Naive capabilities for %v", tpl)
		}
		if _, err := Listener(wire, "n", "", "10443", slots, Cert{}, Options{}); err == nil {
			t.Fatal("Naive must have a node certificate")
		}
		c, err := ClientConfig(tpl, ClientInput{Name: "n", Host: "vpn.example", Port: 10443, SNI: "vpn.example", Slot: slots[1]})
		if err != nil {
			t.Fatal(err)
		}
		m := c.Mihomo
		if c.URI != "" || m["type"] != "naive" || m["protocol"] != tc.protocol || m["server"] != "203.0.113.2" ||
			m["port"] != 8443 || m["sni"] != "proxy.example" || m["username"] != slots[1].Name || m["password"] != slots[1].Secret ||
			m["udp"] != true || m["udp-over-tcp"] != true || m["udp-over-tcp-version"] != 2 {
			t.Fatalf("unexpected Naive client %v", c)
		}
		for _, key := range []string{"ca", "tls", "client-fingerprint", "fingerprint", "skip-cert-verify", "network", "congestion-controller"} {
			if _, ok := m[key]; ok {
				t.Errorf("unexpected %s on public Naive client", key)
			}
		}
	}
	for _, value := range []string{"null", "udp", "[]", "[null]", "[quic]", "[tcp, udp]", "[udp, udp]", "[tcp, 1]"} {
		if err := Validate(mustParse(t, "type: naive\nnetwork: "+value), Options{}); code(err) != "naive_network" {
			t.Errorf("network %s: %v", value, err)
		}
	}
}
