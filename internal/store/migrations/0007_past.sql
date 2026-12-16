-- What happened on pull requests in the last year, for the numbers of the week.
CREATE TABLE stories (
  owner   TEXT    NOT NULL COLLATE NOCASE,
  repo    TEXT    NOT NULL COLLATE NOCASE,
  number  INTEGER NOT NULL,
  last    INTEGER NOT NULL, -- when the last of it happened
  content TEXT    NOT NULL, -- JSON, without the texts that people wrote
  PRIMARY KEY (owner, repo, number)
) STRICT, WITHOUT ROWID;

-- From when to when the stories are complete, for which owners, and in which form they are written.
CREATE TABLE past (
  id     INTEGER PRIMARY KEY CHECK (id = 1),
  since  INTEGER NOT NULL,
  until  INTEGER NOT NULL,
  owners TEXT    NOT NULL,
  form   INTEGER NOT NULL
) STRICT;

-- The reports that Riposte has written.
CREATE TABLE reports (
  path    TEXT    PRIMARY KEY,
  week    TEXT    NOT NULL, -- such as 2026-W51
  written INTEGER NOT NULL,
  hash    TEXT    NOT NULL  -- of what was written, to see whether you changed it since
) STRICT, WITHOUT ROWID;
