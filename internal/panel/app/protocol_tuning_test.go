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
