package presets

import (
	"encoding/base64"
	"strings"
	"testing"

	"mikan/internal/proto"
)

func TestCloneEveryPreset(t *testing.T) {
	for _, p := range All {
		if p.ID == Custom {
			continue
		}
		t.Run(p.ID, func(t *testing.T) {
			src, err := NewConfig(p.ID, "public.example:443")
			if err != nil {
				t.Fatal(err)
			}
			orig, _ := proto.Parse(src)
			got, err := CloneTemplate(src)
			if err != nil {
				t.Fatal(err)
			}
			if got.Type() != p.Type || got.Network() != p.Network {
				t.Fatal("protocol changed")
			}
			if err := proto.Validate(got, proto.Options{}); err != nil {
				t.Fatal(err)
			}
			check := func(a, b map[string]any, keys ...string) {
				t.Helper()
				for _, k := range keys {
					if a[k] != nil && (b[k] == nil || b[k] == a[k]) {
						t.Errorf("expected a fresh %s", k)
					}
				}
			}
			check(orig, got, "psk", "key", "password", "obfs-password", "decryption", "ws-path", "grpc-service-name")
			if rc, ok := orig["reality-config"].(map[string]any); ok {
				next := got["reality-config"].(map[string]any)
				check(rc, next, "private-key")
				if next["dest"] != rc["dest"] || strings.Contains(proto.Marshal(got), rc["short-id"].([]any)[0].(string)) {
					t.Fatal("target changed or short-id reused")
				}
			}
		})
	}
}

func TestCloneCustomTuning(t *testing.T) {
	src, _ := NewConfig(PresetPQ, "127.0.0.1:21355")
	tpl, _ := proto.Parse(src)
	seed := base64.RawURLEncoding.EncodeToString(make([]byte, 64))
	old := tpl["decryption"].(string)
	tpl["decryption"] = old + ".100-200." + seed
	tpl["mikan"] = map[string]any{"sni443": true, "client": map[string]any{
		"server": "source.example", "sni": "source.example", "port": 54321, "fingerprint": "firefox",
		"xhttp": map[string]any{"max-receive-buffer-per-stream": 65536},
	}}
	tpl["xhttp-config"].(map[string]any)["host"] = "source.example"
	got, err := CloneTemplate(proto.Marshal(tpl))
	if err != nil {
		t.Fatal(err)
	}
	for _, oldValue := range []string{old, seed, "source.example", "127.0.0.1", "54321", "sni443"} {
		if strings.Contains(proto.Marshal(got), oldValue) {
			t.Error("copy contains old secrets or bindings")
		}
	}
	if x, ok := proto.XHTTPOf(got); !ok || x.MaxReceiveBufferPerStream != "65536" || got.Ext().Client.Fingerprint != "firefox" {
		t.Error("client tuning missing")
	}
	if d := got["decryption"].(string); !strings.Contains(d, ".100-200.") || len(d) != len(tpl["decryption"].(string)) {
		t.Error("VLESS encryption chain changed")
	}
	if err := proto.Validate(got, proto.Options{}); err != nil {
		t.Fatal(err)
	}
}
