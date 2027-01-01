package infraalerts

import (
	"context"
	"fmt"
	"html"
	"slices"
	"strings"

	"mikan/internal/nodeapi"
	"mikan/internal/panel/hysteresis"
	"mikan/internal/panel/nodesync"
	"mikan/internal/panel/store/db"
)

const (
	// Seven health checks five seconds apart cover half a minute. Missing
	// one check is fine, but a gap in reporting interrupts a streak.
	loadFailSamples = 7
	loadMaxGap      = 3 * roundInterval
)

// checkLoad samples host-wide usage for the admin. Each metric has its own
// tracker and never changes a node's public availability.
func (m *Monitor) checkLoad(ctx context.Context, st *persistentState, cfg AlertsConfig, n db.Node, hv nodesync.HealthView, active map[string]bool, t *texts) {
	if !cfg.AdminEnabled || cfg.CPUThreshold == 0 && cfg.RAMThreshold == 0 {
		return
	}
	sys := hv.Health.System
	age := m.now().Sub(hv.CheckedAt)
	fresh := hv.OK && !hv.CheckedAt.IsZero() && age >= 0 && age <= loadMaxGap && sys != (nodeapi.System{})
	observe := func(metric string, threshold int, percent float64) {
		if threshold <= 0 || threshold > 100 {
			return
		}
		// A new threshold starts a new observation period.
		key := fmt.Sprintf("load/%d/%s/%d", n.ID, metric, threshold)
		active[key] = true
		s := st.Samples[key]
		valid := fresh && percent >= 0 && percent <= 100
		if !valid || hv.CheckedAt.Sub(s.Checked) > loadMaxGap {
			// An outage is neither a high reading nor a recovery. Keep any
			// confirmed incident open and forget only incomplete streaks.
			if s.BadRounds != 0 || s.GoodRounds != 0 {
				s.BadRounds, s.GoodRounds = 0, 0
				st.Samples[key] = s
			}
			if !valid {
				return
			}
		}
		level, format := hysteresis.Healthy, t.loadRecovered
		if percent >= float64(threshold) {
			level, format = hysteresis.Degraded, t.loadHigh
		}
		text := fmt.Sprintf(format, html.EscapeString(n.Name), metric, percent, threshold)
		if m.observe(st, key, level, hv.CheckedAt, loadFailSamples, hysteresis.RecoverAfter, text) && m.world != nil && hv.CheckedAt.After(m.world.at) {
			// The node list is cached for 15s. Recheck only at a transition
			// in case the admin disabled or removed the node in the meantime.
			current, err := m.store.Q.GetNode(ctx, n.ID)
			if err != nil || current.Enabled == 0 {
				delete(active, key)
			}
		}
	}
	observe("CPU", cfg.CPUThreshold, sys.CPUPercent)
	ram := -1.0
	if sys.MemTotal != 0 && sys.MemUsed <= sys.MemTotal {
		ram = 100 * float64(sys.MemUsed) / float64(sys.MemTotal)
	}
	observe("RAM", cfg.RAMThreshold, ram)
}

// Disabled or removed nodes and changed thresholds must not leave either a
// tracker or its retries in the queue, including the group and Discord copies.
func forgetInactiveLoads(st *persistentState, active map[string]bool) {
	for key := range st.Samples {
		if strings.HasPrefix(key, "load/") && !active[key] {
			delete(st.Samples, key)
		}
	}
	st.Pending = slices.DeleteFunc(st.Pending, func(d delivery) bool {
		key := d.Key
		if d.Of == targetAdmin {
			_, key, _ = strings.Cut(key, "|")
		}
		if !strings.HasPrefix(key, "load/") {
			return false
		}
		// observe appends the observation time to the sample key.
		return !active[key[:strings.LastIndexByte(key, '/')]]
	})
}
