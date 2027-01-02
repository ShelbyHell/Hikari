package node

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/hub/executor"
)

// Loading and replacing an outbound must not start tsnet or make network
// requests. A real start would create the state directory before dialing.
func TestTailscaleRuntime(t *testing.T) {
	home := t.TempDir()
	old := C.Path.HomeDir()
	C.SetHomeDir(home)
	defer C.SetHomeDir(old)
	const raw = `mode: rule
proxies:
  - name: TAILSCALE
    type: tailscale
    hostname: test-node
    auth-key: test-only
    control-url: https://control.invalid
    state-dir: tailscale/0123456789abcdef0123456789abcdef
    advertise-tags: [tag:server]
    accept-routes: false
    exit-node: 100.64.0.1
    exit-node-allow-lan-access: false
    udp: true
rules:
  - MATCH,TAILSCALE
`
	// Compare the advertised capability to the real upstream parser, including
	// the default and explicitly disabled builds.
	upstream, err := executor.ParseWithBytes([]byte(raw))
	var ts tailscaleRuntime
	if !tailscaleSupported {
		if err == nil {
			t.Fatal("mihomo accepted Tailscale in an unadvertised build")
		}
		if _, _, err := ts.parse([]byte(raw)); err == nil {
			t.Fatal("unsupported Tailscale must fail without falling back to DIRECT")
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	if err := upstream.Proxies[tailscaleProxy].Close(); err != nil {
		t.Fatal(err)
	}
	cfg, changed, err := ts.parse([]byte(raw))
	if err != nil || !changed {
		t.Fatalf("initial parse: changed=%v err=%v", changed, err)
	}
	first := cfg.Proxies[tailscaleProxy]
	if first == nil || first.Type() != C.Tailscale || !first.SupportUDP() {
		t.Fatal("real Tailscale proxy missing")
	}
	for _, v := range []string{raw, strings.Replace(raw, "MATCH,TAILSCALE", "IN-NAME,in-test,TAILSCALE", 1)} {
		cfg, changed, err = ts.parse([]byte(v))
		if err != nil || changed || cfg.Proxies[tailscaleProxy] != first {
			t.Fatalf("rule reload did not reuse tsnet: changed=%v err=%v", changed, err)
		}
		found := false
		for _, provider := range cfg.Providers {
			for _, p := range provider.Proxies() {
				if p.Name() == tailscaleProxy && p.Adapter() == first.Adapter() {
					found = true
				}
			}
		}
		if !found {
			t.Fatal("GLOBAL provider kept the temporary reject proxy")
		}
	}
	for _, bad := range []string{
		strings.Replace(raw, "tag:server", "invalid-tag", 1),
		strings.Replace(raw, "MATCH,TAILSCALE", "MATCH,MISSING", 1),
		strings.Replace(raw, "tailscale/0123456789abcdef0123456789abcdef", "../outside", 1),
	} {
		if _, _, err := ts.parse([]byte(bad)); err == nil || ts.proxy != first {
			t.Fatal("invalid configuration displaced the active proxy")
		}
	}
	cfg, changed, err = ts.parse([]byte(strings.Replace(raw, "100.64.0.1", "100.64.0.2", 1)))
	if err != nil || !changed || cfg.Proxies[tailscaleProxy] == first {
		t.Fatalf("changed exit did not replace proxy: changed=%v err=%v", changed, err)
	}
	cfg, changed, err = ts.parse([]byte("rules: [\"MATCH,DIRECT\"]"))
	if err != nil || !changed || ts.proxy != nil || cfg.Proxies[tailscaleProxy] != nil {
		t.Fatalf("removing Tailscale: changed=%v err=%v", changed, err)
	}
	if _, err := os.Stat(filepath.Join(home, "tailscale")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("tsnet started during config parse: %v", err)
	}
}
