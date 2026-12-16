# Design

## Context

What's in the numbers and the report is in [the product spec](../../../../docs/product.md#the-week).

## Goals / Non-Goals

**Goals:** numbers you can trust, and a draft that takes two minutes to finish.

**Non-Goals:** reports about a team or about other people. Sending anything anywhere. Goals and targets.

## Decisions

**Riposte counts, Claude writes.** A language model is good at sentences and unreliable at counting. Claude gets finished facts and isn't asked for numbers.

**The draft is checked.** Every pull request and number in it has to be in the facts. Anything else is marked in the file for you to look at.

**Claude runs without tools** and without keeping the conversation. The facts contain text by other people, and this way it can only become words on a page.

**Medians instead of averages.** One pull request that waited over the holidays shouldn't colour the whole week.

**The past comes from GitHub**, so the trend works from the first day. Claude's share starts when Riposte does, and says so.

## Risks / Trade-offs

- [Few pull requests make trends jumpy] → With fewer than three in a week, the number is shown without a verdict.
- [A report contains work data] → It's stored locally, readable only by you, and never sent.
