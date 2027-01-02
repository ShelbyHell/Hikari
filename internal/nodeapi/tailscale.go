package nodeapi

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"mikan/internal/hostname"
)

const TailscaleKind = "tailscale"

type TailscaleOptions struct {
	Hostname      string   `json:"hostname" maxLength:"63"`
	ControlURL    string   `json:"control_url,omitempty" maxLength:"1024"`
	ExitNode      string   `json:"exit_node" maxLength:"253"`
	AdvertiseTags []string `json:"advertise_tags,omitempty" maxItems:"32"`
	Ephemeral     bool     `json:"ephemeral"`
	AcceptRoutes  bool     `json:"accept_routes"`
	AllowLAN      bool     `json:"exit_node_allow_lan_access"`
	UDP           bool     `json:"udp"`
}

type Tailscale struct {
	TailscaleOptions
	AuthKey string `json:"auth_key"`
	// A registration gets an isolated directory under the node's mihomo home.
	StateID string `json:"state_id"`
}

var (
	tsLabel = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$`)
	tsTag   = regexp.MustCompile(`^tag:[a-zA-Z][a-zA-Z0-9-]*$`)
	tsState = regexp.MustCompile(`^[0-9a-f]{32}$`)
)

func validControlURL(s string) bool {
	u, err := url.Parse(s)
	if err != nil || len(s) > 1024 || u.Scheme != "https" || u.User != nil || strings.ContainsAny(s, " ?#") ||
		(!hostname.Valid(u.Hostname()) && !tsLabel.MatchString(u.Hostname())) || strings.HasSuffix(u.Host, ":") {
		return false
	}
	if p := u.Port(); p != "" {
		n, err := strconv.ParseUint(p, 10, 16)
		return err == nil && n > 0
	}
	return true
}

func (t Tailscale) InvalidField() string {
	if !tsState.MatchString(t.StateID) {
		return "state_id"
	}
	if !tsLabel.MatchString(t.Hostname) {
		return "hostname"
	}
	if !tsLabel.MatchString(t.ExitNode) && !hostname.Valid(t.ExitNode) {
		return "exit_node"
	}
	if t.ControlURL != "" && !validControlURL(t.ControlURL) {
		return "control_url"
	}
	if t.AuthKey == "" || len(t.AuthKey) > 4096 || strings.ContainsFunc(t.AuthKey, func(r rune) bool { return r < 33 || r > 126 }) {
		return "auth_key"
	}
	if len(t.AdvertiseTags) > 32 {
		return "advertise_tags"
	}
	seen := map[string]bool{}
	for _, tag := range t.AdvertiseTags {
		if len(tag) > 256 || !tsTag.MatchString(tag) || seen[strings.ToLower(tag)] {
			return "advertise_tags"
		}
		seen[strings.ToLower(tag)] = true
	}
	return ""
}
