-- name: Seen :one
SELECT keys FROM seen WHERE owner = ? AND repo = ? AND number = ? AND role = ?;

-- name: SaveSeen :exec
INSERT INTO seen (owner, repo, number, role, keys, at) VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT (owner, repo, number, role) DO UPDATE SET keys = excluded.keys, at = excluded.at;

-- name: ForgetSeen :exec
DELETE FROM seen WHERE owner = ? AND repo = ? AND number = ?;
