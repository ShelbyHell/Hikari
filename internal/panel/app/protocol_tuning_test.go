package app

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"mikan/internal/proto"
)

type tunedInbound struct {
	ID      int64
	Network string
	Config  string
	Tuning  *proto.ProtocolTuning
	Title   string
	SubName string `json:"sub_name"`
}

func readTuned(t *testing.T, raw []byte) tunedInbound {
	t.Helper()
	var v tunedInbound
	if err := json.Unmarshal(raw, &v); err != nil || v.ID == 0 || v.Tuning == nil {
		t.Fatalf("invalid tuning response: %v", err)
	}
	return v
}

func TestSudokuTuningOverHTTP(t *testing.T) {
	k := newKeyHarness(t)
	path := k.api + "/inbounds"
	s := &proto.SudokuV2Tuning{UDPMode: "off", Conns: "3", PaddingRate: "0,15", TableType: "prefer_entropy", HTTPMask: true}
	body := map[string]any{"preset": "sudoku_v2", "tuning": proto.ProtocolTuning{Sudoku: s}}
	r, b := k.do(http.MethodPost, path, body, k.csrf)
	if r.StatusCode != http.StatusCreated {
		t.Fatalf("post: %d %s", r.StatusCode, b)
	}
	v := readTuned(t, b)
	s.PaddingRate = "0.15"
	if v.Network != "tcp" || v.Tuning.Sudoku == nil || *v.Tuning.Sudoku != *s {
		t.Fatalf("initial: %s %+v", v.Network, v.Tuning.Sudoku)
	}
	initial, _ := proto.Parse(v.Config)
	path += "/" + idOf(v.ID)
	s.UDPMode = "force"
	delete(body, "preset")
	r, b = k.do(http.MethodPatch, path, body, k.csrf)
	if r.StatusCode != 422 || !strings.Contains(string(b), "sudoku_httpmask") || !strings.Contains(string(b), "body.tuning") {
		t.Fatalf("mask conflict: %d %s", r.StatusCode, b)
	}
	s.HTTPMask = false
	s.Conns = "0"
	r, b = k.do(http.MethodPatch, path, body, k.csrf)
	if r.StatusCode != 422 || !strings.Contains(string(b), "sudoku_conns") {
		t.Fatalf("conns: %d", r.StatusCode)
	}
	s.Conns, s.PaddingRate = "", "0"
	r, b = k.do(http.MethodPatch, path, body, k.csrf)
	if r.StatusCode != 200 {
		t.Fatalf("patch: %d %s", r.StatusCode, b)
	}
	v = readTuned(t, b)
	final, _ := proto.Parse(v.Config)
	if v.Network != "udp" || *v.Tuning.Sudoku != *s || initial["key"] == nil || final["key"] != initial["key"] || final["conns"] != nil || final["httpmask"] != nil {
		t.Fatal("edit lost the key or retained disabled fields")
	}
}

func TestSnellTuningOverHTTP(t *testing.T) {
	k := newKeyHarness(t)
	path := k.api + "/inbounds"
	s := &proto.SnellTuning{Version: 6, Mode: "unshaped", UserKey: "client", UDP: true}
	body := map[string]any{"preset": "snell_v6", "tuning": proto.ProtocolTuning{Snell: s}}
	r, b := k.do(http.MethodPost, path, body, k.csrf)
	if r.StatusCode != 201 {
		t.Fatalf("post: %d %s", r.StatusCode, b)
	}
	v := readTuned(t, b)
	initial, _ := proto.Parse(v.Config)
	if *v.Tuning.Snell != *s || initial.Ext().Client.UserKey != s.UserKey {
		t.Fatal("lost Snell settings")
	}
	path += "/" + idOf(v.ID)
	delete(body, "preset")
	s.Version, s.Mode = 5, ""
	r, b = k.do(http.MethodPatch, path, body, k.csrf)
	if r.StatusCode != 422 || !strings.Contains(string(b), "snell_userkey") {
		t.Fatalf("userkey on v5: %d", r.StatusCode)
	}
	s.UserKey = ""
	body["client"] = map[string]any{"server": "proxy.example.org", "port": 443, "sni": ""}
	r, b = k.do(http.MethodPatch, path, body, k.csrf)
	if r.StatusCode != 200 {
		t.Fatalf("patch: %d %s", r.StatusCode, b)
	}
	v = readTuned(t, b)
	final, _ := proto.Parse(v.Config)
	if v.Title != "Snell v5" || v.SubName == "Snell v6" || *v.Tuning.Snell != *s || initial["psk"] == nil || final["psk"] != initial["psk"] || final["mode"] != nil || final.Ext().Client.Port != 443 {
		t.Fatal("incorrect Snell v5 conversion")
	}
}

func TestNaiveTuningOverHTTP(t *testing.T) {
	k := newKeyHarness(t)
	path := k.api + "/inbounds"
	n := &proto.NaiveTuning{Protocol: "quic", Congestion: "bbr", Profile: "standard", CWND: "48"}
	p := &proto.ProtocolTuning{Naive: n}
	body := map[string]any{"preset": "naive_quic", "tuning": p}
	r, b := k.do(http.MethodPost, path, body, k.csrf)
	if r.StatusCode != 201 {
		t.Fatalf("post: %d %s", r.StatusCode, b)
	}
	v := readTuned(t, b)
	if v.Network != "udp" || *v.Tuning.Naive != *n || !strings.Contains(v.Config, "cwnd: 48") {
		t.Fatal("missing QUIC settings")
	}
	path += "/" + idOf(v.ID)
	delete(body, "preset")
	n.CWND = "-27"
	r, b = k.do(http.MethodPatch, path, body, k.csrf)
	if r.StatusCode != 422 || !strings.Contains(string(b), "naive_cwnd") {
		t.Fatalf("negative window: %d", r.StatusCode)
	}
	n.CWND, n.Congestion = "", "cubic"
	r, b = k.do(http.MethodPatch, path, body, k.csrf)
	if r.StatusCode != 422 || !strings.Contains(string(b), "naive_congestion") {
		t.Fatalf("BBR profile with cubic: %d", r.StatusCode)
	}
	*n = proto.NaiveTuning{Protocol: "https"}
	p.Snell = &proto.SnellTuning{Version: 6}
	r, b = k.do(http.MethodPatch, path, body, k.csrf)
	if r.StatusCode != 422 || !strings.Contains(string(b), "tuning_type") {
		t.Fatalf("mixed settings: %d", r.StatusCode)
	}
	p.Snell = nil
	r, b = k.do(http.MethodPatch, path, body, k.csrf)
	if r.StatusCode != 200 {
		t.Fatalf("switch to HTTPS: %d %s", r.StatusCode, b)
	}
	v = readTuned(t, b)
	if *v.Tuning.Naive != *n || v.Network != "tcp" || !strings.Contains(v.SubName, "HTTPS") || !strings.Contains(v.Title, "HTTPS") || strings.Contains(v.Config, "cwnd") || strings.Contains(v.Config, "bbr") {
		t.Fatal("incorrect switch to HTTPS")
	}
}
