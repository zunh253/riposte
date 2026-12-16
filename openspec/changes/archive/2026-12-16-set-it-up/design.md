# Design

## Context

The file's layout is shown in [the tech spec](../../../../docs/architecture.md#configuration).

## Goals / Non-Goals

**Goals:** a working setup in under two minutes, and errors that fix themselves once read.

**Non-Goals:** a settings screen in the dashboard. Syncing settings between computers.

## Decisions

**Setup proposes, you decide.** It looks at the pull requests you opened or reviewed in the last 90 days, the clones beside the current folder and in the usual places, and the Rex sessions. Repositories where you're only a guest don't count, and neither do worktrees. Then it shows the whole file before writing it. Asking question after question would be slower and hide the result.

**An existing file is never overwritten.** Setup shows what it would add and leaves your comments and order alone. New teams and repositories go to the end of the file. A new owner is only mentioned, because adding it would mean rewriting your line.

**Unknown settings are errors.** Ignoring a typo silently is worse than refusing to start, so the message names the line and the closest valid setting.

## Risks / Trade-offs

- [Guessing the team from issue keys can be wrong] → The guess is visible before saving, and one line to change.
- [A broken file could lock you out of a running dashboard] → It keeps the last good settings and shows the error.
