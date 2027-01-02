package app

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"mikan/internal/nodeapi"
	"mikan/internal/panel/store/db"
)

func TestGostRelayAPI(t *testing.T) {
	k := newKeyHarness(t)
	const path = "/nodes/1/gost-relay"
	const password = "hidden-test-password"
	const header = "sensitive-header-value"
	call := func(method, url string, body any, code int) string {
		t.Helper()
		r, b := k.do(method, k.api+url, body, k.csrf)
		if r.StatusCode != code || strings.Contains(string(b), password) || strings.Contains(string(b), header) {
			t.Fatalf("%s %s status %d, unexpected response or credentials returned", method, url, r.StatusCode)
		}
		return string(b)
	}
	rows, err := k.st.Q.ListNodeInbounds(t.Context(), 1)
	if err != nil || len(rows) == 0 {
		t.Fatal("no inbounds", err)
	}
	edit := "/inbounds/" + idOf(rows[0].ID)
	route := map[string]string{"outbound": "gost-relay"}
	if !strings.Contains(call("PATCH", edit, route, 422), "outbound_missing") {
		t.Fatal("missing config")
	}
	if !strings.Contains(call("GET", path, nil, 200), `"configured":false`) {
		t.Fatal("initial")
	}
	body := map[string]any{"server": "relay.example.org", "port": 443, "tls": true, "sni": "relay.example.org", "ws": true, "path": "/edge", "mux": true, "udp": true, "username": "user", "password": password, "headers": map[string]string{"X-Token": header}}
	if r, _ := k.asKey(k.full, "PUT", path, body); r.StatusCode != http.StatusForbidden {
		t.Fatal(r.StatusCode)
	}
	if r, _ := k.asKey(k.full, "GET", path, nil); r.StatusCode != http.StatusForbidden {
		t.Fatal(r.StatusCode)
	}
	for key, value := range map[string]any{"server": "https://bad", "port": 65536, "sni": "bad/path", "path": "//other.example", "password": strings.Repeat("x", 256), "headers": map[string]string{"X-Test": header + "\r\n"}} {
		old := body[key]
		body[key] = value
		call("PUT", path, body, 422)
		body[key] = old
	}
	if !strings.Contains(call("PUT", path, body, 200), `"has_password":true`) {
		t.Fatal("password flag")
	}
	delete(body, "password")
	delete(body, "headers")
	body["udp"] = false
	call("PUT", path, body, 200)
	raw, err := k.st.Q.GetNodeOutbound(t.Context(), db.GetNodeOutboundParams{NodeID: 1, Kind: "gost-relay"})
	var g nodeapi.GostRelay
	if err != nil || json.Unmarshal([]byte(raw), &g) != nil || g.UDP || g.Password != password || g.Headers["X-Token"] != header {
		t.Fatal("secret retention")
	}
	body["server"] = "different.example.org"
	if !strings.Contains(call("PUT", path, body, 422), "outbound_reenter") {
		t.Fatal("destination changed")
	}
	if r, _ := k.asKey(k.full, "PATCH", edit, route); r.StatusCode != 403 {
		t.Fatal(r.StatusCode)
	}
	call("PATCH", edit, route, 200)
	if !strings.Contains(call("GET", path, nil, 200), rows[0].Name) {
		t.Fatal("no inbound")
	}
	call("DELETE", path, nil, 409)
	call("PATCH", edit, map[string]string{"outbound": "direct"}, 200)
	call("DELETE", path, nil, 204)
	if !strings.Contains(call("GET", path, nil, 200), `"configured":false`) {
		t.Fatal("delete")
	}
}

func TestTailscaleAPI(t *testing.T) {
	k := newKeyHarness(t)
	const path = "/nodes/1/tailscale"
	const key = "example-ts-key"
	call := func(method, url string, body any, status int) string {
		t.Helper()
		r, b := k.do(method, k.api+url, body, k.csrf)
		if r.StatusCode != status || strings.Contains(string(b), key) || strings.Contains(string(b), "state_id") {
			t.Fatalf("%s %s status %d, expected %d or sensitive data returned", method, url, r.StatusCode, status)
		}
		return string(b)
	}
	read := func() nodeapi.Tailscale {
		t.Helper()
		raw, err := k.st.Q.GetNodeOutbound(t.Context(), db.GetNodeOutboundParams{NodeID: 1, Kind: "tailscale"})
		var ts nodeapi.Tailscale
		if err != nil || json.Unmarshal([]byte(raw), &ts) != nil || ts.InvalidField() != "" {
			t.Fatal("missing or invalid profile")
		}
		return ts
	}
	body := map[string]any{"hostname": "hikari-1", "exit_node": "gateway", "accept_routes": false, "ephemeral": false, "exit_node_allow_lan_access": false, "udp": true, "control_url": "", "advertise_tags": []string{"tag:hikari"}}
	if !strings.Contains(call("PUT", path, body, 422), "tailscale_key_required") {
		t.Fatal("key must be required on first registration")
	}
	body["auth_key"] = key
	for _, method := range []string{"GET", "PUT", "DELETE"} {
		if r, _ := k.asKey(k.full, method, path, body); r.StatusCode != http.StatusForbidden {
			t.Fatalf("API key allowed for %s: %d", method, r.StatusCode)
		}
	}
	for field, invalid := range map[string]any{
		"hostname": "-a", "exit_node": "gateway:443", "control_url": "http://server.test",
		"auth_key": key + "\n", "advertise_tags": []string{"tag:node", "tag:node"},
	} {
		old := body[field]
		body[field] = invalid
		call("PUT", path, body, 422)
		body[field] = old
	}
	if !strings.Contains(call("PUT", path, body, 200), `"has_auth_key":true`) {
		t.Fatal("missing key flag")
	}
	first := read()
	delete(body, "auth_key")
	body["exit_node"] = "100.64.0.2"
	call("PUT", path, body, 200)
	if ts := read(); ts.StateID != first.StateID || ts.AuthKey != key || ts.ExitNode != "100.64.0.2" {
		t.Fatal("changing exit must retain device registration")
	}
	for field, value := range map[string]any{"hostname": "other", "control_url": "https://ctrl.example.org", "ephemeral": true, "advertise_tags": []string{"tag:other"}} {
		old := body[field]
		body[field] = value
		if !strings.Contains(call("PUT", path, body, 422), "tailscale_key_required") {
			t.Fatal("registration changed without an explicit key", field)
		}
		body[field] = old
	}
	body["control_url"] = "https://ctrl.example.org:8443"
	body["auth_key"] = key + "-new"
	call("PUT", path, body, 200)
	if ts := read(); ts.StateID == first.StateID || ts.AuthKey != key+"-new" {
		t.Fatal("key rotation did not isolate device state")
	}
	rows, err := k.st.Q.ListNodeInbounds(t.Context(), 1)
	if err != nil || len(rows) == 0 {
		t.Fatal("no inbounds", err)
	}
	edit := "/inbounds/" + idOf(rows[0].ID)
	call("PATCH", edit, map[string]string{"outbound": "tailscale"}, 200)
	if !strings.Contains(call("GET", path, nil, 200), rows[0].Name) {
		t.Fatal("missing user")
	}
	call("DELETE", path, nil, 409)
	call("PATCH", edit, map[string]string{"outbound": "direct"}, 200)
	call("DELETE", path, nil, 204)
}
