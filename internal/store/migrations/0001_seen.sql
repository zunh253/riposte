-- What was already reported about a pull request, per role. No row means that nobody has looked yet.
CREATE TABLE seen (
  owner   TEXT    NOT NULL COLLATE NOCASE,
  repo    TEXT    NOT NULL COLLATE NOCASE,
  number  INTEGER NOT NULL,
  role    TEXT    NOT NULL,
  keys    TEXT    NOT NULL, -- a JSON list
  at      INTEGER NOT NULL, -- Unix seconds
  PRIMARY KEY (owner, repo, number, role)
) STRICT, WITHOUT ROWID;
