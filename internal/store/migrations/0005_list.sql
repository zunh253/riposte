-- The last known state of each pull request in your list, so that it's there before GitHub answers.
CREATE TABLE snapshots (
  owner   TEXT    NOT NULL COLLATE NOCASE,
  repo    TEXT    NOT NULL COLLATE NOCASE,
  number  INTEGER NOT NULL,
  form    INTEGER NOT NULL, -- how the content is written. Another form than today's is read again from GitHub
  mark    TEXT    NOT NULL, -- what the overview said when this was read
  read    INTEGER NOT NULL,
  content TEXT    NOT NULL, -- JSON, without the texts that people wrote
  PRIMARY KEY (owner, repo, number)
) STRICT, WITHOUT ROWID;

-- When the whole list was last compared with GitHub.
CREATE TABLE refreshed (
  id INTEGER PRIMARY KEY CHECK (id = 1),
  at INTEGER NOT NULL
) STRICT;

ALTER TABLE sessions ADD COLUMN doing TEXT NOT NULL DEFAULT '';
ALTER TABLE sessions ADD COLUMN since INTEGER NOT NULL DEFAULT 0;
