package infraalerts

import (
	"context"
	"strings"
	"testing"
	"time"

	"mikan/internal/nodeapi"
	"mikan/internal/panel/nodesync"
	"mikan/internal/panel/settings"
	"mikan/internal/panel/store/db"
)

func TestLoadThresholds(t *testing.T) {
	for _, c := range []AlertsConfig{{CPUThreshold: -1}, {CPUThreshold: 101}, {RAMThreshold: -1}, {RAMThreshold: 101}} {
		if err := c.Validate(); err != ErrLoadThreshold {
			t.Errorf("%+v: %v", c, err)
		}
	}
}

func TestLoadAlertsAndRecovery(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	m := &Monitor{now: func() time.Time { return now }}
	n := db.Node{ID: 2, Name: "A <B>", Enabled: 1}
	cfg := AlertsConfig{AdminEnabled: true, CPUThreshold: 80, RAMThreshold: 90}
	st := persistentState{Samples: map[string]sampleState{}}
	hv := nodesync.HealthView{OK: true}
	high := nodeapi.System{CPUPercent: 80, MemUsed: 90, MemTotal: 100}
	low := nodeapi.System{CPUPercent: 15, MemUsed: 35, MemTotal: 100}
	sample := func(sys nodeapi.System) {
		now = now.Add(roundInterval)
		hv.Health.System, hv.CheckedAt = sys, now
		active := map[string]bool{}
		m.checkLoad(t.Context(), &st, cfg, n, hv, active, &enTexts)
		m.checkLoad(t.Context(), &st, cfg, n, hv, active, &enTexts) // the same health report never counts twice
		forgetInactiveLoads(&st, active)
	}
	for range loadFailSamples - 1 {
		sample(high)
	}
	sample(low)
	for range loadFailSamples - 1 {
		sample(high)
	}
	hv.OK = false
	sample(high)
	hv.OK = true
	sample(high)
	now = now.Add(time.Minute)
	for range loadFailSamples - 1 {
		sample(high)
	}
	if len(st.Pending) != 0 {
		t.Fatalf("spike or interrupted streak: %+v", st.Pending)
	}
	for range 15 {
		sample(high)
	}
	if len(st.Pending) != 2 || !strings.Contains(st.Pending[0].Text, "CPU") || !strings.Contains(st.Pending[1].Text, "RAM") ||
		!strings.Contains(st.Pending[0].Text, "A &lt;B&gt;") || !strings.Contains(st.Pending[1].Text, "90%") {
		t.Fatalf("want one alert per metric: %+v", st.Pending)
	}
	for _, d := range st.Pending {
		if d.Target != targetAdmin {
			t.Fatalf("private alert leaked to %q", d.Target)
		}
	}
	st.Pending = nil
	sample(low)
	hv.OK = false
	sample(low)
	hv.OK = true
	sample(low)
	sample(nodeapi.System{})
	sample(nodeapi.System{CPUPercent: 105, MemTotal: 1, MemUsed: 2})
	sample(low)
	if len(st.Pending) != 0 {
		t.Fatalf("invalid or interrupted recovery: %+v", st.Pending)
	}
	sample(nodeapi.System{CPUPercent: 20}) // no RAM data
	if len(st.Pending) != 1 || !strings.Contains(st.Pending[0].Text, "CPU") || !strings.Contains(st.Pending[0].Text, "dropped") {
		t.Fatalf("CPU recovery: %+v", st.Pending)
	}
	for range 4 {
		sample(low)
	}
	if len(st.Pending) != 2 || !strings.Contains(st.Pending[1].Text, "RAM") {
		t.Fatalf("RAM recovery: %+v", st.Pending)
	}
	st.Pending = copyOut(st.Pending, func(string) bool { return true }, cfg, true, true)
	cfg.CPUThreshold = 0
	sample(high)
	if len(st.Pending) != 3 || len(st.Samples) != 1 {
		t.Fatalf("disabled CPU left retries or samples: %+v", st)
	}
	cfg.RAMThreshold = 89
	sample(high)
	if len(st.Pending) != 0 || len(st.Samples) != 1 {
		t.Fatalf("threshold change left old retries or samples: %+v", st)
	}
	cfg.AdminEnabled = false
	sample(high)
	if len(st.Samples) != 0 {
		t.Fatalf("admin off retained samples: %+v", st)
	}
}

type loadRuntime struct {
	warpRuntime
	health nodesync.HealthView
}

func (r *loadRuntime) Health(id int64) (nodesync.HealthView, bool) { return r.health, id == 1 }

type loadSink struct{ texts []string }

func (s *loadSink) Post(_ context.Context, _, text string) error {
	s.texts = append(s.texts, text)
	return nil
}

// Round trips through the database and the normal queue, with Discord alone.
func TestLoadRound(t *testing.T) {
	st, ctx := testMonitorStore(t)
	set := settings.New(st.Q)
	now := time.Now()
	rt, sink := &loadRuntime{}, &loadSink{}
	rt.health.OK = true
	rt.health.Health.System = nodeapi.System{CPUPercent: 95, MemTotal: 100, MemUsed: 94}
	cfg := AlertsConfig{AdminEnabled: true, CPUThreshold: 90}
	if err := settings.Set(ctx, set, KeyConfig, cfg); err != nil {
		t.Fatal(err)
	}
	if err := settings.Set(ctx, set, KeyDiscord, Discord{URL: "stub"}); err != nil {
		t.Fatal(err)
	}
	monitor := func() *Monitor {
		m := New(st, set, rt, nil, nil, nil, nil, nil, func() time.Time { return now })
		m.discord = sink
		return m
	}
	m := monitor()
	rounds := func(count int) {
		for range count {
			now = now.Add(roundInterval)
			rt.health.CheckedAt = now
			m.round(ctx)
			m.delivering.Wait()
		}
	}
	rounds(loadFailSamples)
	m = monitor()
	rounds(loadFailSamples)
	if len(sink.texts) != 1 || !strings.Contains(sink.texts[0], "высокая нагрузка") || !strings.Contains(sink.texts[0], "CPU") {
		t.Fatalf("one sustained alert across restarts: %q", sink.texts)
	}
	rt.health.Health.System.CPUPercent = 30
	rounds(2)
	if len(sink.texts) != 2 || !strings.Contains(sink.texts[1], "снизилась") {
		t.Fatalf("no recovery: %q", sink.texts)
	}
	// Disable right before the alert, while the monitor still has a cached
	// copy of the node's previous settings.
	rounds(1)
	rt.health.Health.System.CPUPercent = 99
	rounds(loadFailSamples - 1)
	if _, err := st.DB.ExecContext(ctx, "UPDATE nodes SET enabled=0 WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	rounds(loadFailSamples + 2)
	if len(sink.texts) != 2 {
		t.Fatalf("disabled node alerted: %q", sink.texts)
	}
}
