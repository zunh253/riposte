# Proposal

## Why

Riposte starts Claude with `/defend <link> hold` and trusts the installed skill to know that word. A skill of the same name from somewhere else doesn't. It reads the link, ignores the rest, and merges without asking. A missing skill is harmless but confusing: a session opens and can't do anything.

## What Changes

- Nothing starts when the skill isn't installed, or when you chose hold and the installed skill can't hold. The message names the command that fixes it.

## Capabilities

### New Capabilities

### Modified Capabilities

- `claude-sessions`: starting only with a skill that fits

## Impact

One look at the installed skill before a session starts. A skill that you edited still works, as long as it holds.
