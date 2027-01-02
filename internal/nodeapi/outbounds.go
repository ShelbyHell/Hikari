package nodeapi

import (
	"encoding/json"
	"net/url"
	"strings"

	"golang.org/x/net/http/httpguts"

	"mikan/internal/hostname"
)

type RoutedInbound struct {
	Outbound string          `json:"outbound"`
	Config   json.RawMessage `json:"config"`
}

func (in Inbound) TemplateJSON() json.RawMessage {
	if in.Routed != nil {
		return in.Routed.Config
	}
	return in.Config
}

const GostRelayKind = "gost-relay"

func IsUpstream(kind string) bool {
	return kind == GostRelayKind || kind == TailscaleKind
}

// GostOptions is the public part of a node's relay configuration. Keep
// passwords and arbitrary WebSocket headers out of panel response types.
type GostOptions struct {
	Server   string `json:"server" maxLength:"253"`
	Port     int    `json:"port" minimum:"1" maximum:"65535"`
	Username string `json:"username,omitempty" maxLength:"255"`
	WS       bool   `json:"ws"`
	Path     string `json:"path,omitempty" maxLength:"1024"`
	Host     string `json:"host,omitempty" maxLength:"253"`
	TLS      bool   `json:"tls"`
	SNI      string `json:"sni,omitempty" maxLength:"253"`
	Mux      bool   `json:"mux"`
	UDP      bool   `json:"udp"`
}

type GostRelay struct {
	GostOptions
	Password string            `json:"password,omitempty"`
	Headers  map[string]string `json:"headers,omitempty"`
}

// InvalidField returns a field name only. Neither credentials nor malformed
// headers should appear in an error response or in the sync log.
func (g GostRelay) InvalidField() string {
	if !hostname.Valid(g.Server) {
		return "server"
	}
	if g.Port < 1 || g.Port > 65535 {
		return "port"
	}
	if len(g.Username) > 255 || strings.ContainsAny(g.Username, "\x00\r\n") {
		return "username"
	}
	if len(g.Password) > 255 || strings.ContainsAny(g.Password, "\x00\r\n") {
		return "password"
	}
	if g.Mux && !g.WS {
		return "mux"
	}
	if g.SNI != "" && (!g.TLS || !hostname.Valid(g.SNI)) {
		return "sni"
	}
	if g.Host != "" && (!g.WS || !hostname.Valid(g.Host)) {
		return "host"
	}
	if g.Path != "" {
		u, err := url.ParseRequestURI(g.Path)
		if !g.WS || err != nil || len(g.Path) > 1024 || !strings.HasPrefix(g.Path, "/") || strings.HasPrefix(g.Path, "//") || u.Host != "" || strings.ContainsAny(g.Path, " #\r\n") {
			return "path"
		}
	}
	if len(g.Headers) > 16 || !g.WS && len(g.Headers) != 0 {
		return "headers"
	}
	seen := map[string]bool{}
	for k, v := range g.Headers {
		key := strings.ToLower(k)
		if len(k) > 128 || len(v) > 2048 || !httpguts.ValidHeaderFieldName(k) || !httpguts.ValidHeaderFieldValue(v) || seen[key] ||
			strings.HasPrefix(key, "sec-websocket-") {
			return "headers"
		}
		switch key {
		case "host", "upgrade", "connection", "content-length", "transfer-encoding", "proxy-connection":
			return "headers"
		}
		seen[key] = true
	}
	return ""
}
