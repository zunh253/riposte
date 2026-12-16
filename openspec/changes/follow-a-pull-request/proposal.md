# Proposal

## Why

The `/attack` and `/defend` skills depend on a Python script to know what a pull request needs and when something happens. Riposte takes that job over first, so the dashboard and the skills share one set of rules from the start.

## What Changes

- Read a pull request and say what blocks it and what's new for an author or a reviewer.
- Wait for news without busy polling, and wake only for things that matter.
- Print who did what and when.
- Treat everything other people wrote as unsafe until cleaned.

## Capabilities

### New Capabilities

- `pull-request-state`: what a pull request needs now, and what's new since the last look
- `pull-request-watching`: waiting until there's news worth acting on
- `pull-request-history`: a readable timeline with names and local times
- `safe-reading`: reading GitHub without writing to it, and showing other people's text safely

### Modified Capabilities

## Impact

New commands `state`, `watch`, `history` and `done`. First use of the database. Needs a signed-in `gh`.
