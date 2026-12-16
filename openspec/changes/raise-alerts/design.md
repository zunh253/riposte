# Design

## Context

Rex turns status reports from any program into tab marks, notifications, a Dock badge and sounds, each with its own setting. See [Rex, in depth](../../../docs/architecture.md#rex-in-depth).

## Goals / Non-Goals

**Goals:** never miss something that needs you, never be told twice.

**Non-Goals:** alerts while the dashboard is closed. E-mail or chat messages.

## Decisions

**Where the terminal can do it, let it.** In Rex, Riposte only reports its status. A click on the notification then opens the right tab, your Rex settings count, and nothing comes twice. Rex plans to send these reports to phones too, which would then work by itself.

**Elsewhere, use the system's own tools** for notifications and sounds, with the terminal bell as a last resort.

**Claude's own questions are already announced by its tab in Rex**, so Riposte doesn't repeat them there.

## Risks / Trade-offs

- [Two programs announce the same thing] → One place decides who announces what, with a test per terminal.
- [A burst after a night offline] → Several at once become one: "4 pull requests need you".
