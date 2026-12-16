-- Claude has prepared a merge or an approval and waits for you. Old rows stay, because they are the history.
CREATE TABLE holds (
  id       INTEGER PRIMARY KEY,
  owner    TEXT    NOT NULL COLLATE NOCASE,
  repo     TEXT    NOT NULL COLLATE NOCASE,
  number   INTEGER NOT NULL,
  kind     TEXT    NOT NULL, -- merge or approve
  head     TEXT    NOT NULL, -- the commit that it's about
  text     TEXT    NOT NULL, -- what Claude says about it
  started  INTEGER NOT NULL, -- Unix seconds, like every time here
  renewed  INTEGER NOT NULL, -- the waiting process is alive as long as this stays recent
  decision TEXT    NOT NULL DEFAULT '', -- go, not-yet, or empty
  note     TEXT    NOT NULL DEFAULT '', -- your reason for "not yet"
  decided  INTEGER NOT NULL DEFAULT 0,
  outcome  TEXT    NOT NULL DEFAULT '', -- go, not-yet, stale, gone, or empty while it's open
  ended    INTEGER NOT NULL DEFAULT 0
) STRICT;

CREATE UNIQUE INDEX one_open_hold ON holds (owner, repo, number) WHERE outcome = '';
CREATE INDEX holds_of_a_pull_request ON holds (owner, repo, number, started);
