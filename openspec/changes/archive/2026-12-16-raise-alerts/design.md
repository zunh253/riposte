# Design

## Context

Rex turns status reports from any program into tab marks, notifications, a Dock badge and sounds, each with its own setting. See [Rex, in depth](../../../../docs/architecture.md#rex-in-depth).

## Goals / Non-Goals

**Goals:** never miss something that needs you, never be told twice.

**Non-Goals:** alerts while the dashboard is closed. E-mail or chat messages.

## Decisions

**Three reasons.** Checks, comments and pushes happen all day, and Claude or the next look at the list deals with them. They aren't worth an interruption, and every one of them would make the three that matter easier to miss.

**Where the terminal can do it, let it.** In Rex, Riposte only reports its status. A click on the notification then opens the right tab, your Rex settings count, and nothing comes twice. Rex plans to send these reports to phones too, which would then work by itself.

**Elsewhere, use the system's own tools** for notifications and sounds, with the terminal bell as a last resort.

**Claude's own questions are already announced by its tab in Rex**, so Riposte doesn't repeat them there. When Claude [calls you in](../2026-12-16-call-you-in/proposal.md), Riposte announces it, because that's about the pull request and stays open when the tab closes.

**Claude's own notifications pause while the dashboard is open.** The skills also notify you, which reaches a phone. Two programs telling the same thing is what this change avoids, so Riposte's commands tell Claude whether somebody already does it. If you want both, there's a setting.

**Alerts come from the full list, never from what's on the screen.** A filter is for your eyes only.

## Risks / Trade-offs

- [Two programs announce the same thing] → One place decides who announces what, with a test per terminal.
- [A burst after a night offline] → Several at once become one: "4 pull requests need you".
