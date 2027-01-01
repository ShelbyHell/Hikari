package node

import (
	"context"
	"encoding/json"
	"net"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"mikan/internal/nodeapi"
)

type relayTarget struct {
	id      int64
	network string
	address string
}

// Take targets exclusively from the applied VLESS REALITY exits. The panel's
// placeholder for an unavailable relay has no REALITY options.
func relayTargets(exits []nodeapi.Exit, ipv6 bool) []relayTarget {
	network := "tcp"
	if !ipv6 {
		network = "tcp4"
	}
	var targets []relayTarget
	for _, exit := range exits {
		id, err := strconv.ParseInt(strings.TrimPrefix(exit.Name, "NODE-"), 10, 64)
		if err != nil || id <= 0 || exit.Name != nodeapi.ExitName(id) {
			continue
		}
		var proxy struct {
			Type    string `json:"type"`
			Server  string `json:"server"`
			Port    uint16 `json:"port"`
			Reality struct {
				Key string `json:"public-key"`
			} `json:"reality-opts"`
		}
		target := relayTarget{id: id, network: network}
		if json.Unmarshal(exit.Proxy, &proxy) == nil && proxy.Type == "vless" && proxy.Reality.Key != "" && proxy.Server != "" && proxy.Port != 0 {
			target.address = net.JoinHostPort(proxy.Server, strconv.Itoa(int(proxy.Port)))
		}
		targets = append(targets, target)
	}
	return targets
}

type relayMeasurements struct {
	mu   sync.Mutex
	last map[relayTarget]nodeapi.RelayLatency
}

// Give unseen and oldest targets priority, retaining the applied order in
// the returned slice. A slow group of exits must not starve the rest.
func (cache *relayMeasurements) refreshOrder(targets []relayTarget) []int {
	var order []int
	for i, t := range targets {
		if t.address != "" {
			order = append(order, i)
		}
	}
	last := func(i int) time.Time {
		if t := cache.last[targets[i]].CheckedAt; t != nil {
			return *t
		}
		return time.Time{}
	}
	slices.SortStableFunc(order, func(a, b int) int { return last(a).Compare(last(b)) })
	return order
}

// Serialize refreshes separately from Apply and Health. Bound both concurrent
// connections and total time. An unattempted exit stays unknown and gets a
// turn next time while completed attempts (including failures) are cached.
func (e *Engine) relayLatencies(ctx context.Context) []nodeapi.RelayLatency {
	cache := &e.latencies
	cache.mu.Lock()
	defer cache.mu.Unlock()
	state := e.shown.Load()
	if state == nil {
		return []nodeapi.RelayLatency{}
	}
	targets := state.relays
	results := make([]nodeapi.RelayLatency, len(targets))
	var wg sync.WaitGroup
	slots := make(chan struct{}, 4)
	for i, target := range targets {
		results[i] = nodeapi.RelayLatency{NodeID: target.id, State: "unknown"}
	}
	now := time.Now()
	for _, i := range cache.refreshOrder(targets) {
		target := targets[i]
		if r, ok := cache.last[target]; ok && r.CheckedAt != nil && now.Sub(*r.CheckedAt) < time.Minute {
			results[i] = r
			continue
		}
		if ctx.Err() != nil {
			continue
		}
		select {
		case slots <- struct{}{}:
		case <-ctx.Done():
			continue
		}
		wg.Go(func() {
			defer func() { <-slots }()
			if ctx.Err() != nil {
				return
			}
			dialer := net.Dialer{Timeout: 2 * time.Second}
			start := time.Now()
			conn, err := dialer.DialContext(ctx, target.network, target.address)
			end := time.Now()
			if err == nil {
				conn.Close()
				ms := float64(end.Sub(start)) / float64(time.Millisecond)
				results[i].Milliseconds = &ms
				results[i].State = "ok"
			} else if ctx.Err() == nil {
				results[i].State = "failed"
			} else {
				return
			}
			results[i].CheckedAt = &end
		})
	}
	wg.Wait()
	// Keep the previous timestamp of skipped exits for queue ordering only.
	// Returning an expired measurement would suggest we checked it this round.
	next := make(map[relayTarget]nodeapi.RelayLatency, len(targets))
	for i, t := range targets {
		if results[i].CheckedAt != nil {
			next[t] = results[i]
		} else if old, ok := cache.last[t]; ok {
			next[t] = old
		}
	}
	cache.last = next
	return results
}
