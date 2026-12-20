# Design

## Context

Today a session's role decides almost everything: which skill starts, what's news, what a hold prepares, and what the list says. There are two roles, and `MyRole()` picks one from the author alone. The session store allows one live session per pull request and role. How sessions, holds and news work in general is in [the tech spec](../../../../docs/architecture.md#how-it-works).

## Goals / Non-Goals

**Goals:** the same flow as attack and defend, with the same commands, for a third kind of work. Riposte stays read-only towards GitHub.

**Non-Goals:** going through all updates of a repository at once. Changing a repository's Renovate or Dependabot settings. Fewer alerts for new updates.

## Decisions

**A third role, `lander`.** The skill calls `state`, `watch`, `hold` and `ask` with `--role lander`. The role decides the news, the kind of hold, the skill's name and what's remembered as seen, so a reviewer with a "merges too" flag would split one idea across two places. `MyRole()` stays as it is: on an update you're still a reviewer, and everything that asks for your side keeps working. Only what a session does goes by the session's role.

**Updates are recognised by their author.** A rule in `pull` takes the extra accounts as an argument. Renovate and Dependabot count when GitHub says the author is a bot with the login `renovate` or `dependabot`, with or without `[bot]`. A new top-level setting, `update_bots`, adds logins of any kind, for a self-hosted Renovate that runs as a normal account. The board's rules get the list from the configuration, so the list, the buttons and `riposte start` agree. Alternatives: every bot would offer to merge release pull requests, which deploy. A label differs between repositories.

**News for the lander** is a reviewer's news, but like an author it hears everybody's comments and reviews, and the bot's own top-level comments too, because that's where Renovate says that it can't update a lockfile. Then a subset of the author's: failed and stuck checks, conflicts, being behind when that blocks, and being ready apart from the approval. That covers finished checks, so the lander doesn't need the reviewer's option for them. Bursts settle as for a reviewer.

**A hold of the kind `approve-and-merge`.** It's stale for the same reasons as a merge, except for the missing approval. The skill writes the approval text and one line about the merge into the same file, and the dashboard shows "Ready to approve and merge". After `GO`, the skill approves and merges that commit. If the merge is refused, it doesn't try another commit without a new hold.

**One session per pull request.** A migration replaces the unique index per pull request and role with one per pull request. Before this change, a pull request could only ever have one role, so no open sessions clash.

**The bot first, by what the pull request offers.** Renovate puts a rebase checkbox in the description, and Dependabot takes `@dependabot rebase` as a comment. The skill ticks the box or writes the comment, then waits with `watch` and a one-hour limit. Without either, or after the hour, it merges the base branch in itself, without a force-push. A commit of its own always leads to a question. This is all in the skill: Riposte only reads.

**The merge** is `gh pr merge --match-head-commit` with the method the repository allows, squash first, as in `/defend`. No `--auto` and no `--admin`: a go-ahead covers one commit, and the rules are the repository's.

**An approved update needs you** when it's ready and GitHub's automatic merge isn't on. The pull request query reads `autoMergeRequest` for that.

**Keys and names.** The keys are named `fleche` and `fleche_auto`, `f` and `F` by default, next to `start`. On an update, `Enter` starts Flèche with the team's default, and `a` and `A` still start an attack. The skill, the role's command and the key names are written without the accent, because they're typed. Buttons say "Flèche". As with attack and defend, the name never leaves your machine: the skill's comments never use it.

**The demo gets one update by Renovate**, so that `--demo` and the pictures show the new button.

## Risks / Trade-offs

- [Renovate stops maintaining a branch that a person pushed to] → That's why the bot comes first. When Claude pushes anyway, its question says that the bot won't update this branch any more.
- [In hold mode, every rebase means another go-ahead] → A go-ahead covers one commit, as everywhere else. Teams that want fewer can finish by themselves.
- [After Claude pushed, GitHub may not count your approval, because the last pusher can't approve] → "Merge anyway" then fails with GitHub's reason, and Claude says who can approve.
- [An app with another name opens updates] → `update_bots` covers it, and `riposte config docs` explains it.

## Migration Plan

A database migration changes the index. `riposte skills install` adds `/fleche`, and until then `doctor` names that command. Sessions that run while the program is updated keep their roles.
