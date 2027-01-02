-- +goose Up
ALTER TABLE inbounds DROP CONSTRAINT inbounds_outbound_check,
  ADD CONSTRAINT inbounds_outbound_check CHECK (outbound IN ('direct', 'warp', 'gost-relay', 'tailscale'));

-- +goose Down
ALTER TABLE inbounds DROP CONSTRAINT inbounds_outbound_check,
  ADD CONSTRAINT inbounds_outbound_check CHECK (outbound IN ('direct', 'warp', 'gost-relay'));
DELETE FROM node_outbounds WHERE kind = 'tailscale';
