-- What Claude asked you, and what you said.
CREATE TABLE questions (
  id       INTEGER PRIMARY KEY,
  owner    TEXT    NOT NULL COLLATE NOCASE,
  repo     TEXT    NOT NULL COLLATE NOCASE,
  number   INTEGER NOT NULL,
  role     TEXT    NOT NULL,
  text     TEXT    NOT NULL,
  context  TEXT    NOT NULL,
  options  TEXT    NOT NULL, -- one per line, the recommended one first
  asked    INTEGER NOT NULL,
  outcome  TEXT    NOT NULL DEFAULT '',
  answer   TEXT    NOT NULL DEFAULT '',
  ended    INTEGER NOT NULL DEFAULT 0,
  told     INTEGER NOT NULL DEFAULT 0 -- 1 when Claude knows the answer
) STRICT;

CREATE INDEX questions_of ON questions (owner, repo, number);
CREATE INDEX questions_open ON questions (outcome) WHERE outcome = '';
