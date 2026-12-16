-- name: Announced :many
SELECT id, looked FROM announced;

-- name: Announce :execrows
INSERT INTO announced (id, at, looked) VALUES (?, ?, ?) ON CONFLICT (id) DO NOTHING;

-- name: LookedAt :exec
UPDATE announced SET looked = 1 WHERE id = ? AND looked = 0;

-- name: ForgetAnnounced :exec
DELETE FROM announced WHERE id = ?;

-- name: DashboardSeen :one
SELECT seen FROM dashboard WHERE id = 1;

-- name: SaveDashboardSeen :exec
INSERT INTO dashboard (id, seen) VALUES (1, ?) ON CONFLICT (id) DO UPDATE SET seen = excluded.seen;
