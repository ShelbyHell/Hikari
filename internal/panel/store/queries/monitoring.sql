-- name: RecordNodeSamples :exec
INSERT INTO node_samples (node_id, sampled_at, reachable, cpu, ram)
SELECT n.id, sqlc.arg(sampled_at)::bigint, s.reachable, s.cpu, s.ram
FROM jsonb_to_recordset(sqlc.arg(samples)::jsonb)
    AS s(node_id bigint, reachable boolean, cpu double precision, ram double precision)
JOIN nodes n ON n.id = s.node_id AND n.enabled <> 0
ON CONFLICT (node_id, sampled_at) DO NOTHING;

-- name: PruneNodeSamples :exec
DELETE FROM node_samples WHERE sampled_at < $1;

-- name: NodeHistory :many
SELECT ((sampled_at - sqlc.arg(start_at)::bigint) / sqlc.arg(step_seconds)::bigint)::bigint AS bucket,
       count(*) AS checks,
       count(*) FILTER (WHERE reachable) AS successes,
       count(cpu) AS measurements,
       coalesce(avg(cpu), 0)::double precision AS cpu,
       coalesce(avg(ram), 0)::double precision AS ram
FROM node_samples
WHERE node_id = sqlc.arg(node_id) AND sampled_at >= sqlc.arg(start_at) AND sampled_at < sqlc.arg(end_at)
GROUP BY 1 ORDER BY 1;
