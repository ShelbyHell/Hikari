package api

import (
	"testing"

	"mikan/internal/panel/domain"
	"mikan/internal/proto"
)

func TestCoreCompatibility(t *testing.T) {
	for _, tc := range []struct {
		n            proto.Needs
		node, client string
	}{
		{proto.Needs{Type: "snell", SnellVersion: 3}, "1.19.28", ""},
		{proto.Needs{Type: "snell", SnellVersion: 4}, "1.19.26", "1.19.26"},
		{proto.Needs{Type: "snell", SnellVersion: 6, SnellUserKey: true}, "1.19.34", "1.19.35"},
		{proto.Needs{Type: "mieru"}, "1.19.16", "1.19.0"},
		{proto.Needs{Type: "hysteria2", Gecko: true}, "1.19.26", "1.19.26"},
		{proto.Needs{Type: "vless", Encryption: true, Transport: "xhttp"}, "1.19.22", "1.19.22"},
		{proto.Needs{Type: "sudoku-v2"}, "1.19.36", "1.19.36"},
	} {
		at := domain.ReportedCore("mihomo v" + tc.node)
		if got := compatibility(at, tc.n); got.Status != "ok" || got.MinimumNode != tc.node || got.MinimumClient != tc.client {
			t.Errorf("%+v: %+v", tc.n, got)
		}
		at.Version[2]--
		if got := compatibility(at, tc.n); got.Status != "too_old" {
			t.Errorf("%+v: %+v", tc.n, got)
		}
		if got := compatibility(domain.NodeCore{}, tc.n); got.Status != "unknown" {
			t.Errorf("%+v: %+v", tc.n, got)
		}
		if got := compatibility(domain.NodeCore{Offline: true}, tc.n); got.Status != "offline" {
			t.Errorf("%+v: %+v", tc.n, got)
		}
	}
}
