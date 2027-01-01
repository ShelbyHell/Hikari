-- +goose Up
-- One snapshot per node and 30-second interval. A missed interval has no row.
CREATE TABLE node_samples (
    node_id BIGINT NOT NULL REFERENCES nodes(id) ON DELETE CASCADE,
    sampled_at BIGINT NOT NULL,
    reachable BOOLEAN NOT NULL,
    cpu DOUBLE PRECISION,
    ram DOUBLE PRECISION,
    PRIMARY KEY (node_id, sampled_at)
);
CREATE INDEX node_samples_sampled_at ON node_samples (sampled_at);

-- +goose Down
DROP TABLE node_samples;
