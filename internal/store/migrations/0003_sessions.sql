-- Which Claude session works on which pull request.
CREATE TABLE sessions (
  id      INTEGER PRIMARY KEY,
  owner   TEXT    NOT NULL COLLATE NOCASE,
  repo    TEXT    NOT NULL COLLATE NOCASE,
  number  INTEGER NOT NULL,
  role    TEXT    NOT NULL,
  claude  TEXT    NOT NULL, -- Claude Code's ID of the session, or its start
  tab     TEXT    NOT NULL DEFAULT '', -- the Rex block, or empty outside of Rex
  started INTEGER NOT NULL,
  touched INTEGER NOT NULL DEFAULT 0, -- when a Riposte command last ran in it, or is still running
  ended   INTEGER NOT NULL DEFAULT 0
) STRICT;

CREATE UNIQUE INDEX one_session_per_role ON sessions (owner, repo, number, role) WHERE ended = 0;
