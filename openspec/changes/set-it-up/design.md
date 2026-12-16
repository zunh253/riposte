# Design

## Context

The file's layout is shown in [the tech spec](../../../docs/architecture.md#configuration).

## Goals / Non-Goals

**Goals:** a working setup in under two minutes, and errors that fix themselves once read.

**Non-Goals:** a settings screen in the dashboard. Syncing settings between computers.

## Decisions

**Setup proposes, you decide.** It looks at your open and recently merged pull requests, the folders beside the current one whose remotes match, and the Rex sessions. Then it shows the whole file before writing it. Asking question after question would be slower and hide the result.

**An existing file is never overwritten.** Setup shows what it would add and leaves your comments and order alone.

**Unknown settings are errors.** Ignoring a typo silently is worse than refusing to start, so the message names the line and the closest valid setting.

## Risks / Trade-offs

- [Guessing the team from issue keys can be wrong] → The guess is visible before saving, and one line to change.
- [A broken file could lock you out of a running dashboard] → It keeps the last good settings and shows the error.
