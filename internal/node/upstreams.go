package node

import (
	"errors"
	"maps"

	"mikan/internal/nodeapi"
)

const gostProxy = "GOST-RELAY"

func supportedUpstreams() []string {
	return []string{nodeapi.GostRelayKind}
}

func upstreamName(st nodeapi.DesiredState, kind string) string {
	if kind == nodeapi.GostRelayKind && st.GostRelay != nil {
		return gostProxy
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
	return out, nil
}
