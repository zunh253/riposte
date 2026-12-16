-- name: Past :one
SELECT * FROM past WHERE id = 1;

-- name: SavePast :exec
INSERT INTO past (id, since, until, owners, form) VALUES (1, ?, ?, ?, ?)
ON CONFLICT (id) DO UPDATE SET since = excluded.since, until = excluded.until, owners = excluded.owners, form = excluded.form;

-- name: Stories :many
SELECT content FROM stories WHERE last >= ? ORDER BY last, owner, repo, number;

-- name: SaveStory :exec
INSERT INTO stories (owner, repo, number, last, content) VALUES (?, ?, ?, ?, ?)
ON CONFLICT (owner, repo, number) DO UPDATE SET last = excluded.last, content = excluded.content;

-- name: DropStories :exec
DELETE FROM stories WHERE last < ?;

-- name: AllSessions :many
SELECT owner, repo, number, role, started, ended FROM sessions WHERE touched > 0 ORDER BY started, id;

-- name: QuestionsAsked :many
SELECT asked FROM questions WHERE asked >= ? ORDER BY asked;

-- name: HoldsDecided :many
SELECT decided FROM holds WHERE decision = 'go' AND decided >= ? ORDER BY decided;

-- name: ReportsOf :many
SELECT * FROM reports WHERE week = ? ORDER BY written DESC, path DESC;

-- name: SaveReport :exec
INSERT INTO reports (path, week, written, hash) VALUES (?, ?, ?, ?)
ON CONFLICT (path) DO UPDATE SET week = excluded.week, written = excluded.written, hash = excluded.hash;
