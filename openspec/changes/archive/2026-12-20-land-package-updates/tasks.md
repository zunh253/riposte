# Tasks

## 1. Rules

- [x] 1.1 Recognise updates: Renovate and Dependabot as bots, with or without `[bot]`, plus extra logins of any kind. A table test covers a person, another bot, both apps and a listed normal account.
- [x] 1.2 Add the role `lander` and its news: a reviewer's, everybody's comments and reviews, the bot's own comments, failed and stuck checks, conflicts, being behind when that blocks, and being ready apart from the approval. A table test has a case for each.
- [x] 1.3 Say what blocks a merge apart from the missing approval, and make the `approve-and-merge` hold stale for exactly that. Tests cover a missing approval (not stale), a conflict and a new head (stale).
- [x] 1.4 Let the board's rules know the update bots. An approved, ready update without GitHub's automatic merge needs you with "Ready to merge", one with it is waiting, and a hold on an update reads "Ready to approve and merge". Tests cover all three.

## 2. Edges

- [x] 2.1 Add the setting `update_bots` and the keys `fleche` and `fleche_auto` (`f`, `F`), with checks and their tests. Document them in `docs/configuration.md`, whose example a test reads.
- [x] 2.2 Read GitHub's automatic merge in the pull request query, and update the recorded example and its test.
- [x] 2.3 Allow one live session per pull request instead of per role, with a migration. A store test shows that a second role on the same pull request is refused.
- [x] 2.4 Let `watch` settle news for the lander as for a reviewer. A time test proves it, and that a conflict wakes it at once.

## 3. Sessions and commands

- [x] 3.1 Start a session with a role: `/fleche` only for an update, `/attack` for someone else's pull request, `/defend` for your own. Tests cover each refusal and its message, and the check that the installed `/fleche` can hold.
- [x] 3.2 Accept `--role lander` in the skills' commands and `fleche` in `riposte start`. Tests cover the new role and a wrong start. Update the commands in `docs/architecture.md`.
- [x] 3.3 Make `doctor` fail when `/fleche` is missing, and test it.

## 4. The skill

- [x] 4.1 Write `skills/fleche/SKILL.md`: quick review, the bot rebases first, a fix of its own leads to a question, one hold for both steps, the merge, and the report. The skill tests pass, and `riposte skills install` with an empty home folder installs it.

## 5. Dashboard

- [x] 5.1 Offer Flèche on updates: it's the main button, attack comes next, defend isn't offered, and `d` says why. `f` and `F` start it, and the help lists them. Action tests cover the buttons and keys.
- [x] 5.2 Add an update by Renovate to the demo, draw the pictures again with `mise run pictures`, and check them at 120, 80 and 42 columns.
- [x] 5.3 Update the keys and words in `docs/design.md`, and Flèche in `docs/product.md` and the README.

## 6. Together

- [x] 6.1 `mise run check` passes.

## Workflow follow-up

- Archive the change in the same pull request, and change the purpose of the skills spec from "both skills" to all three.
