package domain

import (
	"context"
	"database/sql"
	"errors"

	"mikan/internal/panel/presets"
	"mikan/internal/panel/settings"
	"mikan/internal/panel/store/db"
	"mikan/internal/proto"
)

var (
	ErrCloneSameNode = errors.New("clone_same_node")
	ErrClonePort     = errors.New("clone_port_busy")
)

// Clone copies protocol settings into a fresh row. The destination supplies
// its own addresses, certificate, defaults, traffic pool and routing.
func (s *Inbounds) Clone(ctx context.Context, id, nodeID int64, port string, enabled bool) (db.Inbound, error) {
	src, err := s.st.Q.GetInbound(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return db.Inbound{}, ErrUnknownInbound
	}
	if err != nil {
		return db.Inbound{}, err
	}
	node, err := s.node(ctx, nodeID)
	if err != nil {
		return db.Inbound{}, err
	}
	if node.ID == src.NodeID {
		return db.Inbound{}, ErrCloneSameNode
	}
	info, ok := presets.Get(src.Preset)
	if !ok {
		return db.Inbound{}, ErrUnknownPreset
	}
	t, err := presets.CloneTemplate(src.Config)
	if err != nil {
		return db.Inbound{}, err
	}
	port, err = s.clonePort(ctx, node, t.Network(), src.Port, port)
	if err != nil {
		return db.Inbound{}, err
	}
	return s.createTemplate(ctx, node, info, proto.Marshal(t), port, enabled)
}

// Never silently shorten a hopping range or move a port the admin chose.
func (s *Inbounds) clonePort(ctx context.Context, node db.Node, network, original, requested string) (string, error) {
	port := requested
	if port == "" {
		port = original
	}
	lo, hi, ok := parsePort(port)
	if !ok {
		return "", ErrBadPort
	}
	m, err := NodePorts(ctx, s.st.Q, node)
	if err != nil {
		return "", err
	}
	m = m.WithHost(s.host.of(node.ID))
	if holder, busy := m.Busy(port, network, PortHolder{}); busy && (requested != "" || lo != hi) {
		return "", &PortInUseError{holder}
	}
	for p := lo; p <= hi; p++ {
		if requested != "" {
			if m.host.Listens(network, p) {
				return "", ErrClonePort
			}
			continue
		}
		if m.Free(p, network) {
			continue
		}
		if lo != hi {
			return "", ErrClonePort
		}
		anyPort, err := settings.New(s.st.Q).On(ctx, settings.AnyPort)
		if err != nil {
			return "", err
		}
		if free := m.PickPorts(network, anyPort, nil); len(free) > 0 {
			return free[0], nil
		}
		return "", ErrClonePort
	}
	return port, nil
}
