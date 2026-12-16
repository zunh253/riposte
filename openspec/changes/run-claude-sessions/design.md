# Design

## Context

Both ways of running a session are compared in [the tech spec](../../../docs/architecture.md#knowing-what-claude-is-doing). The Rex side has been tried out and works.

## Goals / Non-Goals

**Goals:** one key to start, one key to get there, and always the truth about what Claude is doing.

**Non-Goals:** showing Claude's output inside the dashboard. Answering Claude's questions there. Other agents.

## Decisions

**Link sessions through the skill's own commands.** They run inside the session and know where they are. Matching tab titles would break as soon as Claude renames its tab, and sessions started by hand would stay invisible.

**Start through your interactive shell** in Rex. Only then does Claude get the same environment as when you start it yourself.

**Outside Rex, use Claude's background sessions.** They survive the dashboard, report their state, and can be opened and left again. Opening another terminal's windows would need special code for each of them.

**Ask the terminal what it can do** instead of checking its name. Any terminal that understands the status protocol gets the same treatment as Rex.

## Risks / Trade-offs

- [Switching to another session needs Remote Control in Rex] → Without it, the tab is focused in its session, and Riposte says where to look.
- [On a phone, "open in the browser" could open on the computer] → Links are terminal links that the device itself opens.
- [Rex changes its output] → Recorded examples in tests, and `doctor` checks the version.
