# Design

## Context

The rules and timings come from a script that has followed real pull requests. Packages, the two-step refresh and the database are described in [the tech spec](../../../../docs/architecture.md).

## Goals / Non-Goals

**Goals:** the same answers as the script, testable without a network, and usable by both the commands and the dashboard.

**Non-Goals:** fixing, answering, approving or merging anything. The dashboard.

## Decisions

**News is a set of keys, not a comparison of two states.** Each fact worth waking for gets a stable key, such as a comment's ID or "CI failed on commit X". News is every key that wasn't there at the last look. It survives restarts, and two sessions can follow the same pull request without disturbing each other. Comparing full states would need a rule for every field.

**What was seen is read once, when waiting starts.** If another session looks at the same pull request meanwhile, this one must still report its own news.

**Severity comes from the text.** A comment that starts with "Nit:" or "Question:" isn't a must-fix. The skills write these prefixes, and people understand them.

**Cleaning happens at the edge.** Text is cleaned when it's read from GitHub, so no later code can forget it. IDs and commits are checked against strict patterns instead.

## Risks / Trade-offs

- [GitHub events are a preview and may disappear] → After three failures in a row, checking every 90 seconds takes over.
- [GitHub works out mergeability late and says "unknown"] → Ask again for up to 18 seconds before reporting it as unknown.
- [Only the last 100 threads are read] → Say so when there are more.
