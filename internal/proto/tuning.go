package proto

import (
	"strconv"
	"strings"
)

// ProtocolTuning contains just the editable fields. Keys and unrelated settings
// stay in the current template on the server.
type ProtocolTuning struct {
	Naive  *NaiveTuning    `json:"naive,omitempty"`
	Snell  *SnellTuning    `json:"snell,omitempty"`
	Sudoku *SudokuV2Tuning `json:"sudoku,omitempty"`
}

type NaiveTuning struct {
	Protocol   string `json:"protocol" doc:"https (TCP) или quic (UDP)"`
	Congestion string `json:"congestion"`
	CWND       string `json:"cwnd" doc:"Начальное окно BBR в пакетах, пусто — по умолчанию"`
	Profile    string `json:"profile"`
}

type SnellTuning struct {
	Version int    `json:"version"`
	UDP     bool   `json:"udp"`
	Mode    string `json:"mode"`
	UserKey string `json:"userkey" doc:"Идентификатор клиента Snell v6, доступ по общему PSK"`
}

type SudokuV2Tuning struct {
	UDPMode     string `json:"udp_mode"`
	Conns       string `json:"conns" doc:"Число соединений от 1 до 65535, пусто — по умолчанию"`
	PaddingRate string `json:"padding_rate" doc:"Верхняя граница padding от 0 до 1, пусто — по умолчанию"`
	TableType   string `json:"table_type"`
	HTTPMask    bool   `json:"httpmask"`
}

func TuningOf(t Template) *ProtocolTuning {
	switch t.Type() {
	case "naive":
		n := &NaiveTuning{Protocol: "https"}
		if t.Network() == "udp" {
			n.Protocol, n.Congestion, n.CWND, n.Profile = "quic", t.str("congestion-controller"), scalar(t["cwnd"]), t.str("bbr-profile")
		}
		return &ProtocolTuning{Naive: n}
	case "snell":
		s := &SnellTuning{Version: snellVersionOf(t), UDP: t["udp"] == true, Mode: t.str("mode"), UserKey: t.Ext().Client.UserKey}
		if s.Version == 6 && s.Mode == "" {
			s.Mode = "default"
		}
		return &ProtocolTuning{Snell: s}
	case "sudoku-v2":
		h := t.section("httpmask")
		s := &SudokuV2Tuning{UDPMode: t.str("udp-mode"), Conns: scalar(t["conns"]), TableType: t.str("table-type"), HTTPMask: h != nil && h["disable"] != true}
		if s.UDPMode == "" {
			s.UDPMode = "on"
		}
		s.PaddingRate = scalar(t["padding-rate"])
		if n, ok := t["padding-rate"].(float64); ok {
			s.PaddingRate = strconv.FormatFloat(n, 'f', -1, 64)
		}
		return &ProtocolTuning{Sudoku: s}
	}
	return nil
}

// Apply replaces the whole tuning for one protocol. Use the same checks as
// the YAML editor, with errors attached to the tuning form.
func (p ProtocolTuning) Apply(t Template) error {
	sections := 0
	for _, present := range []bool{p.Snell != nil, p.Sudoku != nil, p.Naive != nil} {
		if present {
			sections++
		}
	}
	if sections != 1 {
		return fail("tuning_type", "type")
	}
	switch {
	case p.Naive != nil && t.Type() == "naive":
		if err := p.Naive.apply(t); err != nil {
			return err
		}
	case p.Snell != nil && t.Type() == "snell":
		s := p.Snell
		t["version"], t["udp"] = s.Version, s.UDP
		if s.Mode == "" {
			delete(t, "mode")
		} else {
			t["mode"] = s.Mode
		}
		setClient(t, "userkey", s.UserKey)
	case p.Sudoku != nil && t.Type() == "sudoku-v2":
		if err := p.Sudoku.apply(t); err != nil {
			return err
		}
	default:
		return fail("tuning_type", "type")
	}
	return Validate(t, Options{})
}

func (s SudokuV2Tuning) apply(t Template) error {
	t["udp-mode"] = s.UDPMode
	for _, key := range []string{"conns", "padding-rate", "table-type", "httpmask"} {
		delete(t, key)
	}
	if raw := strings.TrimSpace(s.Conns); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			return fail("sudoku_conns", "conns")
		}
		t["conns"] = n
	}
	if raw := strings.TrimSpace(s.PaddingRate); raw != "" {
		n, err := strconv.ParseFloat(strings.Replace(raw, ",", ".", 1), 64)
		if err != nil {
			return fail("sudoku_padding", "padding-rate")
		}
		t["padding-rate"] = n
	}
	if s.TableType != "" {
		t["table-type"] = s.TableType
	}
	if s.HTTPMask {
		t["httpmask"] = map[string]any{"disable": false}
	}
	return nil
}

func (n NaiveTuning) apply(t Template) error {
	for _, k := range []string{"congestion-controller", "cwnd", "bbr-profile"} {
		delete(t, k)
	}
	switch n.Protocol {
	case "https":
		if n.Congestion != "" || n.CWND != "" || n.Profile != "" {
			return fail("naive_congestion", "network")
		}
		t["network"] = []any{"tcp"}
		return nil
	case "quic":
		t["network"] = []any{"udp"}
	default:
		return fail("naive_network", "network")
	}
	// These are the controllers accepted by mihomo's QUIC implementation.
	switch n.Congestion {
	case "", "cubic", "new_reno":
		if n.CWND != "" || n.Profile != "" {
			return fail("naive_congestion", "congestion-controller")
		}
	case "bbr_meta_v1":
		if n.Profile != "" {
			return fail("naive_congestion", "bbr-profile")
		}
	case "bbr", "bbr_meta_v2":
		switch n.Profile {
		case "":
		case "conservative", "standard", "aggressive":
			t["bbr-profile"] = n.Profile
		default:
			return fail("naive_congestion", "bbr-profile")
		}
	default:
		return fail("naive_congestion", "congestion-controller")
	}
	if n.Congestion != "" {
		t["congestion-controller"] = n.Congestion
	}
	if raw := strings.TrimSpace(n.CWND); raw != "" {
		size, err := strconv.ParseInt(raw, 10, 32)
		if err != nil || size < 0 {
			return fail("naive_cwnd", "cwnd")
		}
		if size > 0 {
			t["cwnd"] = int(size)
		}
	}
	return nil
}
