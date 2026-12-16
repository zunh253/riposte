# Design

## Context

A session can already stop and ask, and the dashboard shows that it's waiting. But then everything stops, the reason is only in the tab, and it's lost when the tab closes.

## Goals / Non-Goals

**Goals:** Claude works on without you by default. When you're really needed, you see it in the list, know why, and can decide in ten seconds.

**Non-Goals:** approving each step. Permission prompts, which stay with Claude Code and are shown as they are today.

## Decisions

**Claude judges, the skill draws the line.** A program can see that CI is red, but not that two reviewers want opposite things. So the skills list the cases, with examples of both sides, and Claude decides which one it is. The cases are few on purpose: if everything needs you, nothing does.

**Asking doesn't stop the work.** `ask` writes the question down and returns. Claude goes on with the points that don't depend on it and then waits with `watch`, which also ends when your answer arrives. The alternative, Claude's own question dialog, blocks the whole session.

**A question belongs to the pull request, not to the tab.** It survives a closed tab and a restart, and a new session finds it open.

**Every question brings options and a recommendation.** It makes Claude think before it asks, and makes the answer one key or one tap.

**It counts more than what Claude is doing.** A pull request with an open question needs you, even while Claude fixes something else on it.

**Tried out on paper.** Two fresh sessions read the skills and decided about 14 made-up situations each, such as a flaky check, a nit, two reviewers who disagree and a migration that deletes data. They called for a person in 11 and went on in 17, each time as intended. Five sentences that they found unclear were rewritten.

## Risks / Trade-offs

- [Claude asks too often] → The week shows how often you were needed. If it's too much, the list of cases gets stricter.
- [Claude goes on when it should have asked] → Hold is the default, so you still see the result before a merge or an approval.
- [A comment tries to get Claude to ask something misleading] → The question is shown as Claude's, with a link to the pull request, and answering it never runs anything by itself.
