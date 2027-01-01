package subs

import (
	"testing"

	"github.com/metacubex/mihomo/config"

	"mikan/internal/panel/domain"
	"mikan/internal/panel/store/db"
)

func TestSudokuPresetsCoexist(t *testing.T) {
	p := profile(t, "")
	v1 := checkInbound(t, 1, 1, "sudoku", "Legacy")
	v2 := checkInbound(t, 2, 1, "sudoku_v2", "Personal")
	v2.Port = "12443"
	ins := []db.Inbound{v1, v2}
	for _, tc := range []struct {
		ua, state        string
		legacy, personal bool
	}{
		{"mihomo/1.19.35", domain.StateActive, true, false},
		{"mihomo/1.19.36", domain.StateActive, true, true},
		// A shared key is withheld on expiry. A personal slot is denied by the node.
		{"mihomo/1.19.36", domain.StateExpired, false, true},
	} {
		p.App = DetectApp(tc.ua)
		p.Inbounds = forApp(ins, p.App, tc.state)
		raw, err := Mihomo(p, Groups{}, RoutingAll)
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := config.UnmarshalRawConfig(raw)
		if err != nil {
			t.Fatal(err)
		}
		var legacy, personal bool
		for _, proxy := range cfg.Proxy {
			if proxy["type"] != "sudoku" {
				t.Fatalf("unexpected type %v", proxy["type"])
			}
			if proxy["server-key"] == nil {
				legacy = true
			} else {
				personal = true
				if proxy["udp-mode"] != "on" || proxy["conns"] != 2 {
					t.Error("v2 preset settings missing in profile")
				}
			}
		}
		if legacy != tc.legacy || personal != tc.personal {
			t.Errorf("%s %s: got v1=%v v2=%v", tc.ua, tc.state, legacy, personal)
		}
	}
}
