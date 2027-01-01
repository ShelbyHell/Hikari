package nodesync

import (
	"testing"
	"time"

	"mikan/internal/nodeapi"
	"mikan/internal/panel/store/db"
)

func TestNodeSamples(t *testing.T) {
	ctx := t.Context()
	s, _, st, _, clock := setup(t)
	now := clock.Truncate(SampleInterval)
	record := func(at time.Time) {
		t.Helper()
		if err := s.m.recordSamples(ctx, at); err != nil {
			t.Fatal(err)
		}
	}
	record(now) // no check yet
	v := &HealthView{OK: true, CheckedAt: now}
	v.Health.System = nodeapi.System{CPUPercent: 25, MemUsed: 3, MemTotal: 4}
	s.health.Store(v)
	record(now)
	record(now.Add(time.Second))
	record(now.Add(SampleInterval)) // stale
	s.health.Store(&HealthView{CheckedAt: now.Add(2 * SampleInterval)})
	record(now.Add(2 * SampleInterval)) // unreachable
	s.health.Store(&HealthView{OK: true, CheckedAt: now.Add(3 * SampleInterval)})
	record(now.Add(3 * SampleInterval)) // no metrics
	if _, err := st.DB.ExecContext(ctx, "UPDATE nodes SET enabled=0 WHERE id=$1", s.id); err != nil {
		t.Fatal(err)
	}
	s.health.Store(&HealthView{OK: true, CheckedAt: now.Add(4 * SampleInterval)})
	record(now.Add(4 * SampleInterval))
	history := func() []db.NodeHistoryRow {
		t.Helper()
		rows, err := st.Q.NodeHistory(ctx, db.NodeHistoryParams{NodeID: s.id, StartAt: now.Unix(), EndAt: now.Add(time.Hour).Unix(), StepSeconds: 30})
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}
	rows := history()
	if len(rows) != 3 || rows[0].Bucket != 0 || rows[0].Measurements != 1 || rows[0].Cpu != 25 || rows[0].Ram != 75 ||
		rows[1].Successes != 0 || rows[2].Successes != 1 || rows[1].Bucket != 2 || rows[1].Measurements != 0 || rows[2].Bucket != 3 || rows[2].Measurements != 0 {
		t.Fatalf("samples: %+v", rows)
	}
	s.m.prune(ctx, now.Add(32*24*time.Hour))
	if rows := history(); len(rows) != 0 {
		t.Fatalf("not pruned: %+v", rows)
	}
}
