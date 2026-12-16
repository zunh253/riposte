# Proposal

## Why

You shouldn't have to look at the dashboard to learn that something needs you. But a tool that calls for attention too often gets muted.

## What Changes

- A mark on the tab, a notification and a sound when a pull request needs you.
- Every pull request in your list counts, with or without a Claude session.
- Claude can ask for you with a reason, when a decision isn't its to make.
- One reminder when something has waited too long.
- If you want it, alerts while the dashboard is closed.
- Each reason is announced once, and quiet hours are respected.

## Capabilities

### New Capabilities

- `alerts`: getting your attention when, and only when, something waits for you
- `asking-for-you`: how a Claude session says that it needs a person, and why

### Modified Capabilities

## Impact

Shows system notifications and plays sounds. New commands `ask` and `alert`. With your consent, the system's scheduler runs `riposte alert` every five minutes.
