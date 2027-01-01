package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"mikan/internal/nodeapi"
	"mikan/internal/panel/nodesync"
	"mikan/internal/panel/settings"
	"mikan/internal/panel/store/db"
)

func TestPublicStatusAccess(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	const api = "/" + adminPath + "/api/v1"
	const data = "/status/nodes.json"
	files := []string{"/status", "/status/", "/status/style.css", "/status/page.js", data}
	for _, path := range files {
		resp, body := h.do("GET", path, nil, nil)
		if resp.StatusCode != 404 || string(body) != "404 Not Found\n" {
			t.Fatalf("disabled %s: %d %s", path, resp.StatusCode, body)
		}
	}
	if resp, _ := h.login(password, ""); resp.StatusCode != 200 {
		t.Fatal("login")
	}
	csrf := map[string]string{"X-CSRF-Token": h.csrf}
	on := map[string]bool{"public_status": true}
	if resp, _ := h.do("PATCH", api+"/settings", on, nil); resp.StatusCode != 403 {
		t.Fatalf("no CSRF: %d", resp.StatusCode)
	}
	resp, raw := h.do("POST", api+"/api-keys", map[string]string{"name": "test", "scope": "full", "password": password}, csrf)
	var key struct{ Key string }
	if resp.StatusCode != 201 || json.Unmarshal(raw, &key) != nil || key.Key == "" {
		t.Fatal("create full key")
	}
	jar := h.client.Jar
	h.client.Jar = nil
	if resp, b := h.do("PATCH", api+"/settings", on, map[string]string{"Authorization": "Bearer " + key.Key}); resp.StatusCode != 403 || !strings.Contains(string(b), "session_only") {
		t.Fatalf("full API key: %d %s", resp.StatusCode, b)
	}
	h.client.Jar = jar
	if resp, b := h.do("PATCH", api+"/settings", on, csrf); resp.StatusCode != 200 || !strings.Contains(string(b), `"public_status":true`) {
		t.Fatalf("enable: %d %s", resp.StatusCode, b)
	}
	h.client.Jar = nil
	for _, path := range files {
		resp, body := h.do("GET", path, nil, nil)
		if resp.StatusCode != 200 || resp.Header.Get("Cache-Control") != "no-store" || resp.Header.Get("Set-Cookie") != "" || !strings.Contains(resp.Header.Get("Content-Security-Policy"), "default-src 'none'") {
			t.Fatalf("page %s: %d %v", path, resp.StatusCode, resp.Header)
		}
		for _, secret := range []string{adminPath, subPath, "/api/", "https://", "http://"} {
			if strings.Contains(string(body), secret) {
				t.Errorf("unexpected %q in %s", secret, path)
			}
		}
		if path == data && string(body) != "[]" {
			t.Errorf("empty list: %s", body)
		}
	}
	for _, path := range []string{"/status/../status", "/status//page.js", "/status/api/v1/nodes", "/status/secret.txt", "/status/index.html", "/status/" + adminPath} {
		if resp, _ := h.do("GET", path, nil, nil); resp.StatusCode != 404 {
			t.Errorf("%s served: %d", path, resp.StatusCode)
		}
	}
	if resp, _ := h.do("POST", data, nil, nil); resp.StatusCode != 404 {
		t.Errorf("POST: %d", resp.StatusCode)
	}
	for i, name := range []string{"West", "", "   ", "East", "203.0.113.9", "example.com", "2001:db8::2", "<script>", "🇩🇪 Берлин"} {
		n, err := h.st.Q.CreateNode(ctx, db.CreateNodeParams{Name: fmt.Sprintf("internal-%d", i), Address: fmt.Sprintf("192.0.2.%d:443", i+1), CertSha256: fmt.Sprintf("key-%d", i)})
		if err != nil {
			t.Fatal(err)
		}
		enabled := int64(1)
		if name == "East" {
			enabled = 0
		}
		if _, err := h.st.Q.UpdateNode(ctx, db.UpdateNodeParams{ID: n.ID, Name: n.Name, Address: n.Address, PublicName: name, Enabled: enabled}); err != nil {
			t.Fatal(err)
		}
	}
	if _, body := h.do("GET", data, nil, nil); string(body) != `[{"name":"West","state":"unknown"},{"name":"🇩🇪 Берлин","state":"unknown"}]` {
		t.Fatalf("public data: %s", body)
	}
	for k, v := range map[string]any{settings.KeyDomain: "private.example", settings.KeySubDomain: "sub.example", settings.KeySubPort: 8443, settings.KeySNIDomain: "sni.example"} {
		if err := settings.Set(ctx, h.p.Settings, k, v); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := h.p.Apply(ctx); err != nil {
		t.Fatal(err)
	}
	for _, handler := range []http.Handler{h.p.Handler, h.p.SubOnly()} {
		for host, code := range map[string]int{"SUB.example:8443": 200, "private.example": 404, "sni.example": 404, "other.example": 404} {
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, httptest.NewRequest("GET", "https://"+host+data, nil))
			if res.Code != code {
				t.Errorf("host %s: %d", host, res.Code)
			}
		}
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, httptest.NewRequest("GET", "https://sub.example/"+adminPath+"/", nil))
		if res.Code != 404 {
			t.Errorf("admin served: %d", res.Code)
		}
	}
	h.client.Jar = jar
	if _, b := h.do("GET", api+"/settings", nil, nil); !strings.Contains(string(b), `"status_url":"https://sub.example:8443/status"`) {
		t.Fatalf("status url: %s", b)
	}
	if resp, _ := h.do("PATCH", api+"/settings", map[string]bool{"public_status": false}, csrf); resp.StatusCode != 200 {
		t.Fatalf("turn off: %d", resp.StatusCode)
	}
	res := httptest.NewRecorder()
	h.p.SubOnly().ServeHTTP(res, httptest.NewRequest("GET", "https://sub.example"+data, nil))
	if res.Code != 404 {
		t.Fatalf("still available: %d", res.Code)
	}
}

func TestPublicStatusHealth(t *testing.T) {
	now := time.Now()
	good := nodeapi.ListenerStatus{OK: true}
	bad := nodeapi.ListenerStatus{Error: "not for public display"}
	relay := nodeapi.ListenerStatus{Name: nodeapi.RelayListener, OK: true}
	for _, tc := range []struct {
		ok        bool
		age       time.Duration
		listeners []nodeapi.ListenerStatus
		want      string
	}{
		{false, 0, nil, "down"},
		{true, time.Minute * 2, []nodeapi.ListenerStatus{good}, "unknown"},
		{true, 0, []nodeapi.ListenerStatus{good, bad}, "degraded"},
		{true, 0, []nodeapi.ListenerStatus{relay, bad}, "down"},
		{true, 0, []nodeapi.ListenerStatus{good}, "ok"},
	} {
		p := publicStatus{now: func() time.Time { return now }, health: func(int64) (nodesync.HealthView, bool) {
			return nodesync.HealthView{OK: tc.ok, CheckedAt: now.Add(-tc.age), Listeners: tc.listeners}, true
		}}
		if got := p.state(1); got != tc.want {
			t.Errorf("got %s, want %s", got, tc.want)
		}
	}
}
