package node

import (
	"errors"
	"maps"

	"mikan/internal/nodeapi"
)

const gostProxy = "GOST-RELAY"

func supportedUpstreams() []string {
	kinds := []string{nodeapi.GostRelayKind}
	if tailscaleSupported {
		kinds = append(kinds, nodeapi.TailscaleKind)
	}
	return kinds
}

func upstreamName(st nodeapi.DesiredState, kind string) string {
	if kind == nodeapi.GostRelayKind && st.GostRelay != nil {
		return gostProxy
	}
	if kind == nodeapi.TailscaleKind && tailscaleSupported && st.Tailscale != nil {
		return tailscaleProxy
	}
	return ""
}

func upstreamRules(st nodeapi.DesiredState) []string {
	var r []string
	for _, in := range st.Inbounds {
		if in.Routed == nil || !safeRuleValue(in.Name) {
			continue
		}
		name := upstreamName(st, in.Routed.Outbound)
		if name == "" {
			name = "REJECT"
		}
		r = append(r, "IN-NAME,"+in.Name+","+name)
	}
	return r
}

func upstreamProxies(st nodeapi.DesiredState, out []any) ([]any, error) {
	if g := st.GostRelay; g != nil {
		if field := g.InvalidField(); field != "" {
			return nil, errors.New("invalid gost-relay " + field)
		}
		p := map[string]any{
			"name": gostProxy, "type": nodeapi.GostRelayKind, "server": g.Server, "port": g.Port,
			"username": g.Username, "password": g.Password, "ws": g.WS, "tls": g.TLS,
			"sni": g.SNI, "mux": g.Mux, "udp": g.UDP,
		}
		if g.WS {
			headers := map[string]string{}
			maps.Copy(headers, g.Headers)
			if g.Host != "" {
				headers["Host"] = g.Host
			}
			p["ws-opts"] = map[string]any{"path": g.Path, "headers": headers}
		}
		out = append(out, p)
	}
	if t := st.Tailscale; tailscaleSupported && t != nil {
		if field := t.InvalidField(); field != "" {
			return nil, errors.New("invalid tailscale " + field)
		}
		out = append(out, map[string]any{
			"name": tailscaleProxy, "type": nodeapi.TailscaleKind, "hostname": t.Hostname,
			"auth-key": t.AuthKey, "state-dir": "tailscale/" + t.StateID, "control-url": t.ControlURL,
			"advertise-tags": t.AdvertiseTags, "ephemeral": t.Ephemeral, "udp": t.UDP,
			"accept-routes": t.AcceptRoutes, "exit-node": t.ExitNode, "exit-node-allow-lan-access": t.AllowLAN,
		})
	}
	return out, nil
}
