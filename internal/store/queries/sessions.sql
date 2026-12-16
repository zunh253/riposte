-- name: OpenSession :one
SELECT * FROM sessions WHERE owner = ? AND repo = ? AND number = ? AND role = ? AND ended = 0;

-- name: OpenSessions :many
SELECT * FROM sessions WHERE ended = 0 ORDER BY started, id;

-- name: StartSession :one
INSERT INTO sessions (owner, repo, number, role, claude, tab, started, touched) VALUES (?, ?, ?, ?, ?, ?, ?, ?) RETURNING id;

-- name: UpdateSession :exec
UPDATE sessions SET claude = ?, tab = ?, touched = ? WHERE id = ?;

-- name: NoteSession :exec
UPDATE sessions SET doing = ?, since = ? WHERE id = ?;

-- name: EndSession :exec
UPDATE sessions SET ended = ? WHERE id = ? AND ended = 0;

-- name: EndSessionsOf :exec
UPDATE sessions SET ended = ? WHERE owner = ? AND repo = ? AND number = ? AND claude = ? AND ended = 0;
