package nodesync

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"mikan/internal/nodeapi"
	"mikan/internal/panel/store/db"
)

// Only include credentials for exits in use on this node. A stale snapshot
// during detach/delete may refer to a removed exit. Keep its listener marked
// as routed so it stays closed until a fresh snapshot arrives.
func (s *Syncer) loadUpstream(ctx context.Context, st *nodeapi.DesiredState, kind string) error {
	var dest any
	switch kind {
	case nodeapi.GostRelayKind:
		if st.GostRelay != nil {
			return nil
		}
		dest = &st.GostRelay
	case nodeapi.TailscaleKind:
		if st.Tailscale != nil {
			return nil
		}
		dest = &st.Tailscale
	default:
		return errors.New("unknown outbound")
	}
	raw, err := s.m.st.Q.GetNodeOutbound(ctx, db.GetNodeOutboundParams{NodeID: s.id, Kind: kind})
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(raw), dest)
}
