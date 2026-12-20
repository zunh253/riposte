# Proposal

## Why

Package updates from Renovate or Dependabot come in batches, and they're rarely hard. Still, each one needs a review, an approval and a merge, because no bot merges them. When two of them change the same lockfile, the second one conflicts as soon as the first is merged. Today the only button for them is Attack, which reviews in depth and then waits for an author who never merges.

## What Changes

- A third skill, `/fleche`, for update pull requests. It reviews them quickly, asks the bot to rebase when there's a conflict, approves, and merges.
- A conflict is first left to the bot. Claude resolves one itself only when the bot can't be asked or doesn't react. Its own commits would make its own approval worthless.
- If an update needs a change to the code, Claude makes it, pushes it, and calls you in. You choose: someone else reviews it, or you merge it anyway.
- In hold mode, one go-ahead covers both the approval and the merge.
- A new button and keys: `f` holds, `F` finishes by itself. On an update, Flèche is the main button, Attack stays as the second one, and Defend isn't offered.
- Renovate and Dependabot count as update bots. A new setting adds other accounts, such as a self-hosted Renovate that runs as a normal user.
- An approved update that's ready to merge needs you, because nobody else will merge it.
- One session per pull request, instead of one per pull request and role, so that Attack and Flèche never work on the same update.

## Capabilities

### New Capabilities

- `package-updates`: which pull requests are updates, and how `/fleche` takes one from review to merge

### Modified Capabilities

- `skills`: three skills work on pull requests, `/fleche` merges by itself, and `doctor` checks it like the others
- `claude-sessions`: Flèche is started for updates only, one session per pull request, and the buttons on an update
- `go-ahead`: one go-ahead for an approval and a merge together
- `attention`: an approved and ready update needs you
- `pull-request-state`: what's news for whoever lands an update
- `pull-request-watching`: how long news about an update settles

## Impact

New skill file, installed with the others. A third role in the commands that the skills call. A new kind of hold. New keys and a new setting, so the configuration's documentation and the design's key table change. `riposte start` takes `fleche`. Riposte itself still writes nothing to GitHub.
