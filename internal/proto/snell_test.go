package proto

import (
	"strings"
	"testing"
)

func TestSnellVersions(t *testing.T) {
	for _, tc := range []struct {
		settings      string
		version       int
		mode, userkey string
		udp           bool
	}{
		{"", 3, "", "", false},
		{"version: 4\nobfs-opts: {mode: http, host: example.org}", 4, "", "", false},
		{"version: 5\nudp: true", 5, "", "", true},
		{"version: 6", 6, "", "", false},
		{"version: 6\nmode: default", 6, "default", "", false},
		{"version: 6\nmode: unshaped\nudp: true\nmikan: {client: {userkey: label}}", 6, "unshaped", "label", true},
	} {
		tpl := mustParse(t, "type: snell\npsk: test-snell-key\n"+tc.settings)
		node, err := FromJSON(tpl.JSON())
		if err != nil {
			t.Fatal(err)
		}
		l, err := Listener(node, "snell", "", "9443", slots, Cert{}, Options{})
		if err != nil {
			t.Fatal(err)
		}
		c, err := ClientConfig(tpl, ClientInput{Name: "Snell", Host: "vpn.example.com", Port: 9443, Slot: slots[0]})
		if err != nil {
			t.Fatal(err)
		}
		for _, side := range []map[string]any{l, c.Mihomo} {
			if side["version"] != tc.version || side["psk"] != "test-snell-key" || str(side["mode"]) != tc.mode || (side["udp"] == true) != tc.udp {
				t.Errorf("mismatched v%d options: %v", tc.version, side)
			}
			if tc.version == 4 && str(side["obfs-opts"].(map[string]any)["mode"]) != "http" {
				t.Errorf("lost obfs-opts: %v", side)
			}
		}
		if !Shared("snell") || l["users"] != nil || l["userkey"] != nil || l[extKey] != nil || str(c.Mihomo["userkey"]) != tc.userkey {
			t.Errorf("client ID must be outbound only: %v / %v", l, c.Mihomo)
		}
		if n := NeedsOf(tpl); n.SnellVersion != tc.version || n.SnellUserKey != (tc.userkey != "") {
			t.Errorf("client requirements: %+v", n)
		}
	}
}

func TestSnellRejectsInvalidOptions(t *testing.T) {
	for settings, want := range map[string]string{
		"version: 7":                                    "snell_version",
		"version: 6\nobfs-opts: {mode: tls}":            "snell_v6_obfs",
		"version: 5\nmode: default":                     "snell_mode",
		"version: 6\nmode: unsafe-raw":                  "snell_mode",
		"version: 6\nmode: unknown":                     "snell_mode",
		"version: 2\nudp: true":                         "snell_udp",
		"version: 6\nudp: 1":                            "snell_udp",
		"version: 6\nuserkey: x":                        "config_key",
		"version: 5\nmikan: {client: {userkey: label}}": "snell_userkey",
		"version: 6\nmikan: {client: {userkey: true}}":  "snell_userkey",
		"version: 6\nmikan: {client: {userkey: " + strings.Repeat("ю", 128) + "}}": "snell_userkey",
	} {
		tpl := mustParse(t, "type: snell\npsk: test-snell-key\n"+settings)
		if err := Validate(tpl, Options{}); code(err) != want {
			t.Errorf("%q: got %v, want %s", settings, err, want)
		}
	}
	for _, size := range []int{11, 12, 255, 256} {
		tpl := Template{"type": "snell", "version": 6, "psk": strings.Repeat("x", size)}
		err := Validate(tpl, Options{})
		if (err == nil) != (size >= 12 && size <= 255) {
			t.Errorf("v6 PSK of %d bytes: %v", size, err)
		}
	}
}
