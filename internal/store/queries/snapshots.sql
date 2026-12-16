-- name: Snapshots :many
SELECT * FROM snapshots WHERE form = ? ORDER BY owner, repo, number;

-- name: SnapshotKeys :many
SELECT owner, repo, number FROM snapshots;

-- name: SaveSnapshot :exec
INSERT INTO snapshots (owner, repo, number, form, mark, read, content) VALUES (?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (owner, repo, number) DO UPDATE SET form = excluded.form, mark = excluded.mark, read = excluded.read, content = excluded.content
WHERE form <> excluded.form OR mark <> excluded.mark OR read <> excluded.read;

-- name: DropSnapshot :exec
DELETE FROM snapshots WHERE owner = ? AND repo = ? AND number = ?;

-- name: Refreshed :one
SELECT at FROM refreshed WHERE id = 1;

-- name: SaveRefreshed :exec
INSERT INTO refreshed (id, at) VALUES (1, ?) ON CONFLICT (id) DO UPDATE SET at = excluded.at;
