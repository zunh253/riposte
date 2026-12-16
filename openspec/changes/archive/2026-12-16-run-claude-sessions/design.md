# Design

## Context

Both ways of running a session are compared in [the tech spec](../../../../docs/architecture.md#knowing-what-claude-is-doing). The Rex side has been tried out and works.

## Goals / Non-Goals

**Goals:** one key to start, one key to get there, and always the truth about what Claude is doing.

**Non-Goals:** showing Claude's output inside the dashboard. Answering Claude's questions there. Other agents.

## Decisions

**Link sessions through the skill's own commands.** They run inside the session and know where they are. Matching tab titles would break as soon as Claude renames its tab, and sessions started by hand would stay invisible.

**Start through your interactive shell** in Rex. Only then does Claude get the same environment as when you start it yourself.

**Outside Rex, use Claude's background sessions.** They survive the dashboard, report their state, and can be opened and left again. Opening another terminal's windows would need special code for each of them.

**Ask Claude Code what its sessions are doing,** in every terminal alike. It lists those in terminals and in the background, says what each waits for, and answers in under a tenth of a second. Rex's event stream says the same, but only for Rex, and it would need a connection that stays open.

**Claim first, then open.** The link is written before the tab opens, so two starts at the same moment can't both succeed. If opening fails, the link is taken back.

**Jump on the device you're typing on.** Rex knows which client uses Riposte's own terminal, and can tell exactly that one to switch.

## Risks / Trade-offs

- [Switching to another session needs Remote Control in Rex] → Without it, the tab is focused in its session, and Riposte says where to look.
- [Claude Code only documents its list for background sessions] → `doctor` checks the command. If sessions in terminals disappear from it one day, the link from inside the session is still there, and Rex's status can fill in.
- [Rex or Claude Code change their output] → Recorded examples in tests show what we rely on.
