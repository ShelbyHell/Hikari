package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"mikan/internal/nodeapi"
	"mikan/internal/panel/nodesync"
	"mikan/internal/panel/store/db"
)

type NodeHistoryPoint struct {
	T            time.Time `json:"t" doc:"Начало интервала"`
	Checks       int64     `json:"checks" doc:"Количество проверок связи"`
	Successes    int64     `json:"successes" doc:"Сколько раз нода ответила"`
	Measurements int64     `json:"measurements" doc:"Количество замеров нагрузки"`
	CPU          *float64  `json:"cpu,omitempty" doc:"Средняя загрузка процессора сервера в процентах"`
	RAM          *float64  `json:"ram,omitempty" doc:"Средняя доля занятой памяти сервера в процентах"`
}

type nodeHistoryOutput struct {
	Body struct {
		Checks      int64              `json:"checks"`
		Successes   int64              `json:"successes"`
		Missing     int64              `json:"missing" doc:"Интервалы по 30 секунд без наблюдений за весь период"`
		Uptime      *float64           `json:"uptime,omitempty" doc:"Доля успешных проверок в процентах. Нет значения, если проверок не было."`
		StepSeconds int64              `json:"step_seconds"`
		Points      []NodeHistoryPoint `json:"points" doc:"Интервалы по порядку с начала периода, включая пропуски"`
	}
}

func (h *handlers) registerMonitoring() {
	huma.Register(h.api, huma.Operation{
		OperationID: "node-history", Method: http.MethodGet, Path: "/api/v1/nodes/{id}/history",
		Summary: "История доступности и нагрузки ноды", Tags: []string{"node"},
	}, h.nodeHistory)
	huma.Register(h.api, huma.Operation{
		OperationID: "node-relay-latencies", Method: http.MethodGet, Path: "/api/v1/nodes/{id}/relay-latencies",
		Summary: "Задержка от ноды до соседних выходов каскада", Tags: []string{"node"},
	}, h.relayLatencies)
}

func (h *handlers) nodeHistory(ctx context.Context, in *trafficInput) (*nodeHistoryOutput, error) {
	if _, err := h.getNode(ctx, in.ID); err != nil {
		return nil, err
	}
	window, step := 7*24*time.Hour, time.Hour
	switch in.Range {
	case "24h":
		window, step = 24*time.Hour, 10*time.Minute
	case "30d":
		window, step = 30*24*time.Hour, 6*time.Hour
	}
	// Only closed sampling intervals are comparable. The current interval
	// may still be waiting for its first maintenance tick.
	end := h.d.Now().UTC().Truncate(nodesync.SampleInterval)
	start := end.Add(-window)
	out := &nodeHistoryOutput{}
	b := &out.Body
	b.StepSeconds = int64(step / time.Second)
	b.Points = make([]NodeHistoryPoint, window/step)
	for i := range b.Points {
		b.Points[i].T = start.Add(time.Duration(i) * step)
	}
	rows, err := h.d.Store.Q.NodeHistory(ctx, db.NodeHistoryParams{
		NodeID: in.ID, StartAt: start.Unix(), EndAt: end.Unix(), StepSeconds: b.StepSeconds,
	})
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		p := &b.Points[row.Bucket]
		p.Checks, p.Successes = row.Checks, row.Successes
		b.Checks += row.Checks
		b.Successes += row.Successes
		if row.Measurements > 0 {
			p.Measurements, p.CPU, p.RAM = row.Measurements, &row.Cpu, &row.Ram
		}
	}
	b.Missing = int64(window/nodesync.SampleInterval) - b.Checks
	if b.Checks > 0 {
		pct := 100 * float64(b.Successes) / float64(b.Checks)
		b.Uptime = &pct
	}
	return out, nil
}

type relayLatenciesOutput struct {
	Body struct {
		State string                 `json:"state" enum:"ok,disabled,offline,unsupported"`
		Items []nodeapi.RelayLatency `json:"items"`
	}
}

func (h *handlers) relayLatencies(ctx context.Context, in *nodeIDInput) (*relayLatenciesOutput, error) {
	n, err := h.getNode(ctx, in.ID)
	if err != nil {
		return nil, err
	}
	out := &relayLatenciesOutput{}
	b := &out.Body
	b.Items = []nodeapi.RelayLatency{}
	b.State = "offline"
	if n.Enabled == 0 {
		b.State = "disabled"
		return out, nil
	}
	if h.d.Nodes == nil {
		return out, nil
	}
	results, err := h.d.Nodes.RelayLatencies(ctx, n.ID)
	if err != nil {
		var status *nodeapi.StatusError
		if errors.As(err, &status) && status.Status == http.StatusNotFound {
			b.State = "unsupported"
		}
		return out, nil
	}
	b.State = "ok"
	for _, r := range results {
		if r.NodeID <= 0 || r.NodeID == n.ID {
			continue
		}
		switch {
		case r.State == "ok" && r.Milliseconds != nil && *r.Milliseconds >= 0 && *r.Milliseconds <= 6000:
		case r.State == "failed":
			r.Milliseconds = nil
		default:
			r = nodeapi.RelayLatency{NodeID: r.NodeID, State: "unknown"}
		}
		b.Items = append(b.Items, r)
	}
	return out, nil
}
