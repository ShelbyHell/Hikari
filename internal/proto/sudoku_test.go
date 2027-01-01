package proto

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/metacubex/mihomo/transport/sudoku/tsudoku/session"
)

func TestSudokuV2Identities(t *testing.T) {
	private, public := session.GenerateKey()
	tpl := Template{"type": "sudoku-v2", "key": private, "conns": 3, "table-type": "prefer_entropy", "padding-rate": .07}
	if Shared(tpl.Type()) || tpl.Network() != "tcp+udp" {
		t.Fatalf("unexpected listener classification")
	}
	// Panel templates are YAML, while the node receives JSON.
	wire, err := json.Marshal(tpl)
	if err != nil {
		t.Fatal(err)
	}
	node, err := FromJSON(wire)
	if err != nil {
		t.Fatal(err)
	}
	l, err := Listener(node, "v2", "", "7443", slots, Cert{}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	users, _ := l["users"].([]map[string]any)
	if l["key"] != private || l["type"] != "sudoku" || len(users) != len(slots) || l["conns"] != nil || l["table-type"] != nil {
		t.Fatal("incorrect server options")
	}
	seen := map[string]bool{}
	for i, s := range slots {
		c, err := ClientConfig(tpl, ClientInput{Slot: s})
		if err != nil {
			t.Fatal(err)
		}
		m := c.Mihomo
		key, _ := m["key"].(string)
		credential, err := session.Credential(key)
		if err != nil || credential != users[i]["key"] || users[i]["alias"] != s.Name || seen[key] {
			t.Fatalf("slot %d did not receive a unique matching credential", i)
		}
		seen[key] = true
		client, _ := json.Marshal(m)
		if strings.Contains(string(client), private) || key == s.Secret || m["users"] != nil || m["server-key"] != public ||
			m["type"] != "sudoku" || m["udp"] != true || m["conns"] != 3 || m["table-type"] != "prefer_entropy" || c.URI != "" {
			t.Fatal("incorrect client options or leaked server material")
		}
	}
	tpl["key"], _ = session.GenerateKey()
	c, err := ClientConfig(tpl, ClientInput{Slot: slots[0]})
	if err != nil || seen[c.Mihomo["key"].(string)] {
		t.Fatal("rotating the listener did not rotate its user key")
	}
	if _, err := Listener(tpl, "v2", "", "7443", nil, Cert{}, Options{}); err == nil {
		t.Fatal("empty listener must not silently become v1")
	}
}

func TestSudokuV2Template(t *testing.T) {
	key, _ := session.GenerateKey()
	tpl := Template{"type": "sudoku-v2", "key": key}
	for mode, network := range map[string]string{"on": "tcp+udp", "off": "tcp", "force": "udp"} {
		tpl["udp-mode"] = mode
		if err := Validate(tpl, Options{}); err != nil || tpl.Network() != network {
			t.Fatalf("%s: %v, network %s", mode, err, tpl.Network())
		}
	}
	for _, bad := range []Template{
		{"key": "shared"}, {"udp-mode": "invalid"}, {"users": []any{}}, {"conns": -1},
		{"conns": 1.5}, {"padding-rate": 2}, {"padding-min": 1}, {"table-type": "up_ascii_down_entropy"},
		{"httpmask": map[string]any{"mode": "ws"}}, {"udp-mode": "force", "httpmask": map[string]any{}},
	} {
		bad["type"] = "sudoku-v2"
		if bad["key"] == nil {
			bad["key"] = key
		}
		if err := Validate(bad, Options{}); err == nil {
			t.Error("accepted invalid Sudoku v2 options")
		}
	}
}

func TestSudokuPaddingAcrossCoreVersions(t *testing.T) {
	for _, tc := range []struct {
		fields   string
		min, max int
		rate     float64
	}{
		{"padding-min: 2\npadding-max: 7", 2, 7, .07},
		{"padding-min: '2'\npadding-max: '7'", 2, 7, .07},
		{"padding-min: 50", 50, 50, .5},
		{"padding-max: 5", 5, 5, .05},
		{"", 10, 30, .3},
		{"padding-rate: 0.075", 0, 8, .075},
		{"padding-rate: 0", 0, 0, 0},
		{"padding-rate: 1", 0, 100, 1},
	} {
		tpl := mustParse(t, "type: sudoku\nkey: shared\n"+tc.fields)
		l, err := Listener(tpl, "v1", "", "7443", slots, Cert{}, Options{})
		if err != nil || l["padding-rate"] != tc.rate || l["padding-max"] != nil || l["padding-min"] != nil || l["users"] != nil {
			t.Fatalf("%s listener = %v, err %v", tc.fields, l, err)
		}
		c, err := ClientConfig(tpl, ClientInput{Slot: slots[0]})
		m := c.Mihomo
		if err != nil || m["padding-rate"] != tc.rate || m["padding-min"] != tc.min || m["padding-max"] != tc.max || m["key"] != "shared" {
			t.Fatalf("%s client = %v, err %v", tc.fields, m, err)
		}
	}
	for _, bad := range []string{"padding-rate: 1.1", "padding-rate: .nan", "padding-rate: true",
		"padding-min: -1", "padding-max: 101", "padding-min: 5\npadding-max: 4", "padding-rate: 0.1\npadding-min: 2"} {
		if Validate(mustParse(t, "type: sudoku\nkey: shared\n"+bad), Options{}) == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}
