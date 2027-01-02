-- name: GetNodeOutbound :one
SELECT config FROM node_outbounds WHERE node_id = $1 AND kind = $2;

-- name: SaveNodeOutbound :exec
INSERT INTO node_outbounds (node_id, kind, config) VALUES ($1, $2, $3)
ON CONFLICT (node_id, kind) DO UPDATE SET config = excluded.config;

-- name: DeleteNodeOutbound :exec
DELETE FROM node_outbounds WHERE node_id = $1 AND kind = $2;

-- name: NodeOutboundUsers :many
SELECT name FROM inbounds WHERE node_id = $1 AND outbound = $2 ORDER BY name;
