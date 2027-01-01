package app

import (
	_ "embed"
	"encoding/json"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"

	"mikan/internal/nodeapi"
	"mikan/internal/panel/nodesync"
	"mikan/internal/panel/settings"
	"mikan/internal/panel/store/db"
)

// A self-contained page with an exact file list. It shares neither the panel's
// app bundle nor the subscription page's secret base URL.
var (
	//go:embed status/index.html
	statusHTML []byte
	//go:embed status/style.css
	statusCSS []byte
	//go:embed status/page.js
	statusJS []byte
)

type publicStatus struct {
	settings *settings.Settings
	q        *db.Queries
	now      func() time.Time
	health   func(int64) (nodesync.HealthView, bool)
}

type publicStatusRow struct {
	Name  string `json:"name"`
	State string `json:"state"`
}

func (p *publicStatus) serve(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	var body []byte
	var mime string
	switch r.URL.Path {
	case "/status", "/status/":
		body, mime = statusHTML, "text/html; charset=utf-8"
	case "/status/style.css":
		body, mime = statusCSS, "text/css; charset=utf-8"
	case "/status/page.js":
		body, mime = statusJS, "text/javascript; charset=utf-8"
	case "/status/nodes.json":
		mime = "application/json"
	default:
		return false
	}
	ctx := r.Context()
	if on, err := p.settings.On(ctx, settings.PublicStatus); err != nil || !on {
		return false
	}
	ep, err := p.settings.SubEndpoint(ctx)
	if err != nil {
		return false
	}
	host := r.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	if ep.Host != "" && !strings.EqualFold(strings.Trim(host, "[]"), strings.Trim(ep.Host, "[]")) {
		return false
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Robots-Tag", "noindex, nofollow, noarchive")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src data:; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	if body == nil {
		nodes, err := p.q.ListNodes(ctx)
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return true
		}
		rows := make([]publicStatusRow, 0, len(nodes))
		for _, n := range nodes {
			name := strings.TrimSpace(n.PublicName)
			if n.Enabled == 0 || name == "" || unsafeStatusName.MatchString(name) {
				continue
			}
			rows = append(rows, publicStatusRow{Name: name, State: p.state(n.ID)})
		}
		body, _ = json.Marshal(rows)
	}
	w.Header().Set("Content-Type", mime)
	if r.Method == http.MethodGet {
		_, _ = w.Write(body)
	}
	return true
}

// A label copied from an address, URL or long key is not a public display name.
var unsafeStatusName = regexp.MustCompile(`(?i)[[:cntrl:]<>/@\\=]|[[:alnum:]-]+\.[[:alnum:]-]+|::|[[:xdigit:]]+:[[:xdigit:]]+:|[a-z0-9_-]{30,}|private key`)

func (p *publicStatus) state(id int64) string {
	if p.health == nil {
		return "unknown"
	}
	// A check normally runs every five seconds. Never show stale results as live.
	h, ok := p.health(id)
	if !ok || h.CheckedAt.IsZero() || p.now().Sub(h.CheckedAt) > time.Minute {
		return "unknown"
	}
	if !h.OK {
		return "down"
	}
	total, working := 0, 0
	for _, listener := range h.Listeners {
		if listener.Name == nodeapi.RelayListener {
			continue
		}
		total++
		if listener.OK {
			working++
		}
	}
	switch {
	case working == 0:
		return "down"
	case working < total:
		return "degraded"
	default:
		return "ok"
	}
}
