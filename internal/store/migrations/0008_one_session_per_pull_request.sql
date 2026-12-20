-- One live session per pull request, whatever its role, so that an attack and a flèche never work on the same update.
-- Before, a pull request had only one role that fitted. Should two sessions be open anyway, the newest one stays.
UPDATE sessions SET ended = max(started, touched)
WHERE ended = 0 AND id NOT IN (SELECT max(id) FROM sessions WHERE ended = 0 GROUP BY owner, repo, number);

DROP INDEX one_session_per_role;
CREATE UNIQUE INDEX one_session_per_pull_request ON sessions (owner, repo, number) WHERE ended = 0;
