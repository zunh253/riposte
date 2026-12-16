# Design

## Context

Rex turns status reports from any program into tab marks, notifications, a Dock badge and sounds, each with its own setting. See [Rex, in depth](../../../docs/architecture.md#rex-in-depth).

## Goals / Non-Goals

**Goals:** never miss something that needs you, never be told twice.

**Non-Goals:** e-mail or chat messages. A program that runs all the time.

## Decisions

**Where the terminal can do it, let it.** In Rex, Riposte only reports its status. A click on the notification then opens the right tab, your Rex settings count, and nothing comes twice. Rex plans to send these reports to phones too, which would then work by itself.

**Elsewhere, use the system's own tools** for notifications and sounds, with the terminal bell as a last resort.

**Claude's own questions are already announced by its tab in Rex**, so Riposte doesn't repeat them there. A question asked through `riposte ask` is announced by Riposte, because it's about the pull request and stays open when the tab closes.

**A check on a schedule instead of a service.** launchd or systemd starts `riposte alert`, which looks once, announces what's new and ends. There's nothing that can hang or leak, and it's off until you say yes. It uses the same list, the same rules and the same memory of what was announced, so it can't disagree with the dashboard. While a dashboard is open, it does nothing.

**Alerts come from the full list, never from what's on the screen.** A filter is for your eyes only.

## Risks / Trade-offs

- [Two programs announce the same thing] → One place decides who announces what, with a test per terminal.
- [The scheduled check can't sign in, or GitHub is down] → It stays silent for an hour, then says once that it can't check.
- [Claude asks too often] → The skills name the cases: a product decision, a disagreement with a reviewer, something risky. Everything else it decides itself.
- [A burst after a night offline] → Several at once become one: "4 pull requests need you".
