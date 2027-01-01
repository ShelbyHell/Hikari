package subs

import (
	"testing"

	"mikan/internal/panel/presets"
	"mikan/internal/panel/store/db"
	"mikan/internal/proto"
)

func TestSnellCompatibility(t *testing.T) {
	for _, tc := range []struct {
		preset, ua string
		userkey    bool
		reason     string
		minimum    Version
	}{
		{"snell", "clash-verge", false, "", Version{}},
		{"snell_v6", "clash-verge", false, reasonCoreUnknown, Version{1, 19, 34}},
		{"snell_v6", "mihomo/1.19.33", false, reasonCoreTooOld, Version{1, 19, 34}},
		{"snell_v6", "mihomo/1.19.34", false, "", Version{}},
		{"snell_v6", "mihomo/1.19.34", true, reasonCoreTooOld, Version{1, 19, 35}},
		{"snell_v6", "mihomo/1.19.35", true, "", Version{}},
		{"snell_v6", "Stash/3.0", false, reasonUnsupportedApp, Version{}},
	} {
		src, err := presets.NewConfig(tc.preset, "")
		if err != nil {
			t.Fatal(err)
		}
		if tc.userkey {
			src += "\nmikan: {client: {userkey: test}}\n"
		}
		if reason, minimum := appExclusion(db.Inbound{Config: src}, DetectApp(tc.ua), true); reason != tc.reason || minimum != tc.minimum {
			t.Errorf("%s %s userkey=%v: got %q %v, want %q %v", tc.preset, tc.ua, tc.userkey, reason, minimum, tc.reason, tc.minimum)
		}
	}
	for _, version := range []int{4, 5} {
		n := proto.Needs{Type: "snell", SnellVersion: version}
		if DetectApp("mihomo/1.19.25").Supports(n) || !DetectApp("mihomo/1.19.26").Supports(n) {
			t.Errorf("Snell %d should require mihomo 1.19.26", version)
		}
	}
}

func TestSnellExternalUserKey(t *testing.T) {
	p := Profile{External: []ExternalServer{
		{Name: "plain", Mihomo: map[string]any{"type": "snell", "version": "6"}},
		{Name: "labelled", Mihomo: map[string]any{"type": "snell", "version": float64(6), "userkey": "test"}},
	}}
	for ua, want := range map[string]int{"mihomo/1.19.33": 0, "mihomo/1.19.34": 1, "mihomo/1.19.35": 2} {
		p.App = DetectApp(ua)
		ps, err := build(p)
		if err != nil || len(ps) != want {
			t.Fatalf("%s: got %v, %v", ua, ps, err)
		}
		if want == 2 && ps[1].yaml["userkey"] != "test" {
			t.Error("external Snell userkey was lost")
		}
	}
}
