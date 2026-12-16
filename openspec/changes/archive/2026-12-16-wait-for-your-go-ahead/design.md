# Design

## Context

The flow is drawn in [the tech spec](../../../../docs/architecture.md#the-go-ahead). Riposte is read-only towards GitHub, so the Claude session makes the merge or posts the approval.

## Goals / Non-Goals

**Goals:** your decision, about exactly what you saw, with Claude doing the typing.

**Non-Goals:** merging without a session. Undoing a merge. Deciding about several pull requests at once.

## Decisions

**Hold is a word in the prompt** (`/defend <link> hold`), not a setting. The session shows what it was told, and you can type it yourself.

**One process, one hold.** The waiting command is the hold. When it ends, for whatever reason, the hold is gone. That avoids old holds that nobody answers for. A newer hold for the same pull request replaces an older one.

**It watches while it waits.** You may take a day to decide, and a reviewer may comment meanwhile. The same process waits for both, and whatever comes first ends it.

**The skill explains itself.** It passes a short summary: the method and target for a merge, or the review text for an approval, plus anything worth knowing, such as what the merge deploys. The dashboard shows it as Claude's words, not as fact. The commit, approvals and checks shown next to it come from GitHub.

## Risks / Trade-offs

- [Claude has your GitHub login and could merge without asking] → Hold is an agreement with Claude, not a lock. For a lock, use GitHub's branch rules. That's written in the security document too.
- [Auto mode may stop Claude from merging even after your "go"] → Tested first on a real pull request. If it does, the session shows you the exact command.
- [You decide, and the base branch moves at the same moment] → GitHub refuses, Claude brings the branch up to date and holds again.
