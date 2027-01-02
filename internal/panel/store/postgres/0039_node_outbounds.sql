-- +goose Up
-- Node-local upstream settings, never exported in client subscriptions.
CREATE TABLE node_outbounds (
  node_id BIGINT NOT NULL REFERENCES nodes(id) ON DELETE CASCADE,
  kind TEXT NOT NULL,
  config TEXT NOT NULL,
  PRIMARY KEY (node_id, kind)
);
ALTER TABLE inbounds DROP CONSTRAINT inbounds_outbound_check,
  ADD CONSTRAINT inbounds_outbound_check CHECK (outbound IN ('direct', 'warp', 'gost-relay'));

-- +goose Down
-- Refuse a downgrade while a connection still relies on a configured exit.
ALTER TABLE inbounds DROP CONSTRAINT inbounds_outbound_check,
  ADD CONSTRAINT inbounds_outbound_check CHECK (outbound IN ('direct', 'warp'));
DROP TABLE node_outbounds;
