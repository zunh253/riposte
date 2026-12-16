# Proposal

## Why

Merging and approving carry your name. Today the skills do both by themselves. You want Claude to do all the work and still be the one who decides.

## What Changes

- A hold mode for both skills: Claude goes up to "ready" and waits.
- You say "go ahead", or "not yet" with a note.
- A hold is tied to one commit, so you never decide about something you haven't seen.

## Capabilities

### New Capabilities

- `go-ahead`: holding before a merge or an approval, and your decision

### Modified Capabilities

- `skills`: both skills accept a hold mode

## Impact

New command `hold`. Both skills change. The screens for it come with `show-what-needs-you`. Typing `/defend` or `/attack` yourself works as before.
