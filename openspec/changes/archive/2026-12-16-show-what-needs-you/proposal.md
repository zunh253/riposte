# Proposal

## Why

This is the reason Riposte exists: one look that says what needs you, and one key that deals with it.

## What Changes

- The dashboard, with every pull request you're part of in three groups.
- One sentence per pull request about what it waits for.
- Questions from Claude, with their options, answered with one key or tap.
- Progress per pull request, and what was finished today.
- Filtering by team, details, actions and the go-ahead.
- Layouts from a wide screen down to a phone.

## Capabilities

### New Capabilities

- `attention`: which pull requests are shown, which of them need you and why, and in which order
- `dashboard`: the screen, its layouts and how you use it

### Modified Capabilities

- `configuration`: changes apply while the dashboard runs
- `setup`: the dashboard offers it when there's no configuration
- `go-ahead`: the decision is made in the dashboard
- `calling-you-in`: questions are shown and answered
- `claude-sessions`: each pull request shows its session and offers what fits
- `terminals`: the dashboard makes room for a session and comes back, links open on the device in use, and a shortcut in Rex

## Impact

`riposte` opens the dashboard. New command `list`.
