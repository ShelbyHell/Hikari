package node

import (
	"crypto/sha256"
	"encoding/json"
	"errors"

	"github.com/metacubex/mihomo/adapter"
	"github.com/metacubex/mihomo/config"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/tunnel"
)

const tailscaleProxy = "TAILSCALE"

// Engine.Apply owns this adapter under its mutex. A tsnet.Server starts lazily
// and must be the only writer to its state directory, even during rule changes.
type tailscaleRuntime struct {
	key   [sha256.Size]byte
	proxy C.Proxy
}

// parse builds the next config and reports whether to publish a changed adapter.
// NewTailscale registers a global DNS client even before the server starts.
// Validate the rest of the config first with a rejecting proxy of the same
// name, so routine listener updates and failed parses cannot displace it.
func (t *tailscaleRuntime) parse(raw []byte) (*config.Config, bool, error) {
	c, err := config.UnmarshalRawConfig(raw)
	if err != nil {
		return nil, false, err
	}
	var options map[string]any
	for i, p := range c.Proxy {
		if p["type"] != "tailscale" {
			continue
		}
		if !tailscaleSupported {
			return nil, false, errors.New("tailscale outbound requires a node built with with_gvisor")
		}
		if options != nil || p["name"] != tailscaleProxy {
			return nil, false, errors.New("expected a single TAILSCALE outbound")
		}
		options = p
		c.Proxy[i] = map[string]any{"name": tailscaleProxy, "type": "reject"}
	}
	cfg, err := config.ParseRawConfig(c)
	if err != nil {
		return nil, false, err
	}
	if options == nil {
		if t.proxy == nil {
			return cfg, false, nil
		}
		_ = t.proxy.Close()
		*t = tailscaleRuntime{}
		return cfg, true, nil
	}
	// The parser's GLOBAL provider also holds this wrapper. Set its adapter
	// before publishing any part of cfg, so both lookups use the same server.
	slot, ok := cfg.Proxies[tailscaleProxy].(*adapter.Proxy)
	if !ok {
		return nil, false, errors.New("missing TAILSCALE proxy slot")
	}
	encoded, err := json.Marshal(options)
	if err != nil {
		return nil, false, err
	}
	key := sha256.Sum256(encoded)
	changed := t.proxy == nil || t.key != key
	if changed {
		next, err := adapter.ParseProxy(options, adapter.WithTunnelForAPI(tunnel.Tunnel))
		if err != nil {
			return nil, false, err
		}
		// Close before the new server can receive traffic. The old DNS client
		// unregisters by instance ID and cannot remove its successor.
		if t.proxy != nil {
			_ = t.proxy.Close()
		}
		t.key, t.proxy = key, next
	}
	slot.ProxyAdapter = t.proxy.Adapter()
	cfg.Proxies[tailscaleProxy] = t.proxy
	return cfg, changed, nil
}
