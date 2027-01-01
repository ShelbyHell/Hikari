package api

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"mikan/internal/panel/nodesync"
	"mikan/internal/panel/store/db"
)

type NodeHistoryPoint struct {
	T            time.Time `json:"t" doc:"Начало интервала"`
	Measurements int64     `json:"measurements" doc:"Количество замеров нагрузки"`
	CPU          *float64  `json:"cpu,omitempty" doc:"Средняя загрузка процессора сервера в процентах"`
	RAM          *float64  `json:"ram,omitempty" doc:"Средняя доля занятой памяти сервера в процентах"`
}

type nodeHistoryOutput struct {
	Body struct {
		StepSeconds int64              `json:"step_seconds"`
		Points      []NodeHistoryPoint `json:"points" doc:"Интервалы по порядку с начала периода, включая пропуски"`
	}
}

func (h *handlers) registerMonitoring() {
	huma.Register(h.api, huma.Operation{
		OperationID: "node-history", Method: http.MethodGet, Path: "/api/v1/nodes/{id}/history",
		Summary: "История нагрузки ноды", Tags: []string{"node"},
	}, h.nodeHistory)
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
	end := h.d.Now().UTC().Truncate(nodesync.SampleInterval).Add(nodesync.SampleInterval)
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
		if row.Measurements > 0 {
			p.Measurements, p.CPU, p.RAM = row.Measurements, &row.Cpu, &row.Ram
		}
	}
	return out, nil
}
