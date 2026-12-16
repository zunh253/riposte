# Design

## Context

Screens, colours, keys and words are in [the design spec](../../../../docs/design.md). Refreshing in two steps is in [the tech spec](../../../../docs/architecture.md#keeping-the-list-fresh).

## Goals / Non-Goals

**Goals:** the answer in one second, on any screen. Every action by key, click and tap.

**Non-Goals:** reading diffs or whole conversations. Sorting and grouping options.

## Decisions

**One function decides.** What needs you, the sentence and the order come from one place and are used by the dashboard, `list`, alerts and the Rex shortcut. They can't disagree.

**The first matching reason wins.** The reasons form a fixed list, from "Claude asks something" to "it's a draft". One pull request, one sentence.

**Stored data first.** The dashboard opens with the last known list and says how old it is. Waiting two seconds for GitHub every time would make it feel slow.

**The selection follows the pull request, not the row.** When the order changes, what you had selected stays selected, so a key never hits something else.

## Risks / Trade-offs

- [Taps may arrive differently on a phone] → Tried first, before the layouts are built.
- [A tap during a refresh could hit a moved row] → While a finger or button is down, and for half a second after the order changed, rows keep their place.
