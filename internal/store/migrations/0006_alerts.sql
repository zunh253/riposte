-- What you've been told of, for as long as it's true, so that a restart doesn't repeat it.
CREATE TABLE announced (
  id     TEXT    PRIMARY KEY, -- the pull request and the reason
  at     INTEGER NOT NULL,
  looked INTEGER NOT NULL     -- 1 when it was on the screen while you were there
) STRICT, WITHOUT ROWID;

-- When a dashboard was last open. While it is, it does the announcing, and Claude doesn't have to.
CREATE TABLE dashboard (
  id   INTEGER PRIMARY KEY CHECK (id = 1),
  seen INTEGER NOT NULL
) STRICT;
