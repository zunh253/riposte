# Proposal

## Why

When Claude no longer asks before a merge, you have to know. The dashboard says so, but only for a few seconds, and the next message replaces it. If you look away or the file changes twice in a row, you never see it. A repository that joins a team where Claude already finishes by itself isn't mentioned at all.

`doctor` has a similar gap: without the optional `/riposte` skill, it never says that `/attack` or `/defend` is outdated.

## What Changes

- The dashboard keeps saying for what Claude now finishes without asking, until you've confirmed that you saw it or it isn't true any more.
- It also says so for a repository that comes to such a team.
- `/riposte` asks before it adds a repository to such a team.
- `doctor` names missing and outdated skills together.

## Capabilities

### New Capabilities

### Modified Capabilities

- `configuration`: what the dashboard says about finishing by itself, and for how long
- `skills`: adding a repository to a team that finishes by itself, and what `doctor` says about several skills

## Impact

Up to a few lines on top of every screen, only after such a change. What you haven't confirmed is gone when you quit the dashboard. The check still lists those teams.
