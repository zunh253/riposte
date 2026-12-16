-- name: ReplaceHold :exec
UPDATE holds SET outcome = 'gone', ended = ? WHERE owner = ? AND repo = ? AND number = ? AND outcome = '';

-- name: StartHold :one
INSERT INTO holds (owner, repo, number, kind, head, text, started, renewed) VALUES (?, ?, ?, ?, ?, ?, ?, ?) RETURNING id;

-- name: Hold :one
SELECT * FROM holds WHERE id = ?;

-- name: RenewHold :exec
UPDATE holds SET renewed = ? WHERE id = ? AND outcome = '';

-- name: DecideHold :execrows
UPDATE holds SET decision = ?, note = ?, decided = ? WHERE id = ? AND outcome = '' AND decision = '' AND renewed >= ?;

-- name: EndHold :exec
UPDATE holds SET outcome = ?, ended = ? WHERE id = ? AND outcome = '';

-- name: OpenHolds :many
SELECT * FROM holds WHERE outcome = '' AND decision = '' AND renewed >= ? ORDER BY started;

-- name: HoldsOf :many
SELECT * FROM holds WHERE owner = ? AND repo = ? AND number = ? ORDER BY started, id;
