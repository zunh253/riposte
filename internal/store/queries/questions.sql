-- name: AskQuestion :one
INSERT INTO questions (owner, repo, number, role, text, context, options, asked) VALUES (?, ?, ?, ?, ?, ?, ?, ?) RETURNING id;

-- name: OpenQuestions :many
SELECT * FROM questions WHERE outcome = '' ORDER BY asked, id;

-- name: QuestionsOf :many
SELECT * FROM questions WHERE owner = ? AND repo = ? AND number = ? ORDER BY asked, id;

-- name: NewAnswers :many
SELECT * FROM questions
WHERE owner = ? AND repo = ? AND number = ? AND role = ? AND outcome IN ('answered', 'left') AND told = 0 ORDER BY ended, id;

-- name: EndQuestion :execrows
UPDATE questions SET outcome = ?, answer = ?, ended = ? WHERE id = ? AND outcome = '';

-- name: EndQuestionsOf :exec
UPDATE questions SET outcome = 'over', ended = ? WHERE owner = ? AND repo = ? AND number = ? AND outcome = '';

-- name: TellAnswer :exec
UPDATE questions SET told = 1 WHERE id = ?;
