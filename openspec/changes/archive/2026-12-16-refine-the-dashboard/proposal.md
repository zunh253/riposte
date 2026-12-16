# Proposal

## Why

With real pull requests the list is harder to read than with made-up ones. Titles start at a different place in every row, "you" and empty progress bars repeat themselves, and after a busy day "Done today" is longer than everything else together. Switching between teams works with the number keys, but nobody finds that out by looking.

## What Changes

- Each row starts with the title. Whose it is, the repository and the number stand at the right.
- "Done today" shows the newest five. One key or tap shows the rest.
- The details list what's in order as a small table.
- `←` and `→` switch to the team next to the current one, as `Tab` does.
- The title of the tab starts with a sign, so it's found among others.

## Capabilities

### New Capabilities

### Modified Capabilities

- `dashboard`: switching to the next team, and a short "Done today"
- `terminals`: a tab that you recognise

## Impact

Only how things look and three new keys: `next_team`, `previous_team` and `more`. Nothing changes in what is read, stored or started.
