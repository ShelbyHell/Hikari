package nodesync

import (
	"context"
	"encoding/json"
	"time"

	"mikan/internal/nodeapi"
	"mikan/internal/panel/store/db"
)

// SampleInterval is the cadence of the manager's maintenance loop.
const SampleInterval = 30 * time.Second

type nodeSample struct {
	NodeID    int64    `json:"node_id"`
	Reachable bool     `json:"reachable"`
	CPU       *float64 `json:"cpu,omitempty"`
	RAM       *float64 `json:"ram,omitempty"`
}

// Use the latest completed check at each tick. The panel does not backfill
// intervals it missed, or count a stuck health loop as a fresh observation.
func (m *Manager) recordSamples(ctx context.Context, now time.Time) error {
	var samples []nodeSample
	for _, s := range m.Syncers() {
		v := s.Health()
		if v.CheckedAt.IsZero() || now.Sub(v.CheckedAt) >= SampleInterval {
			continue
		}
		sample := nodeSample{NodeID: s.id, Reachable: v.OK}
		sys := v.Health.System
		if v.OK && sys.MemTotal > 0 && sys.MemUsed <= sys.MemTotal && sys.CPUPercent >= 0 && sys.CPUPercent <= 100 {
			ram := 100 * float64(sys.MemUsed) / float64(sys.MemTotal)
			sample.CPU, sample.RAM = &sys.CPUPercent, &ram
		}
		samples = append(samples, sample)
	}
	if len(samples) == 0 {
		return nil
	}
	data, err := json.Marshal(samples)
	if err != nil {
		return err
	}
	return m.st.Q.RecordNodeSamples(ctx, db.RecordNodeSamplesParams{
		SampledAt: now.Truncate(SampleInterval).Unix(), Samples: data,
	})
}

func (m *Manager) RelayLatencies(ctx context.Context, id int64) ([]nodeapi.RelayLatency, error) {
	c, err := clientOf[interface {
		RelayLatencies(context.Context) ([]nodeapi.RelayLatency, error)
	}](m, id)
	if err != nil {
		return nil, err
	}
	return c.RelayLatencies(ctx)
}
