# Design

## Context

The rules in words are in [the product spec](../../../docs/product.md#the-duel), the moments on screen in [the design spec](../../../docs/design.md#when-it-ends).

## Goals / Non-Goals

**Goals:** reward what's good for the code and for teammates. Be right, because a wrong score is worse than none.

**Non-Goals:** ranks, levels, badges, leaderboards, or anything about other people.

## Decisions

**Score only what GitHub can confirm:** threads resolved and reopened, commits, checks, merges. Nobody has to report points, so nobody can forget to, or cheat.

**Touches reward outcomes, never activity.** Counting comments would reward nitpicking. Counting speed alone would reward carelessness, so a riposte needs every point answered.

**Work scores out from events each time.** When a rule changes, old bouts follow.

**Claude's work is yours.** Telling them apart in the score would punish letting Claude help.

## Risks / Trade-offs

- [A reviewer resolves threads without a fix] → For an attack, a touch needs a later commit. For a defence, the resolved thread is enough, because the reviewer agreed.
- [A streak can turn into pressure] → A missed day is only shown as a new start. There's no warning that it's about to break.
