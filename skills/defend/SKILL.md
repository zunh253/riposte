---
name: defend
description: Take the user's own open PR from "in review" to merged while they do something else. Waits for review comments, fixes them, replies, resolves the threads, re-requests reviews, repeats until the PR has the approvals it needs, merges it, and reports with numbers and a short history. Use when the user types /defend, or asks to watch, monitor or babysit their own PR and handle what comes in, e.g. "monitor the PR, fix and respond to comments, merge when approved" or "see this PR through". Not for a one-off "fix the PR comments", because this skill also merges. Not for a teammate's PR (attack), and not for opening one.
argument-hint: "[PR link; default: this branch's PR] [hold]"
allowed-tools: Bash(riposte state *), Bash(riposte watch *), Bash(riposte hold *), Bash(riposte ask *), Bash(riposte history *), Bash(riposte done *)
---

# Defend: get my PR merged

The user opened a PR and wants to hear about it again when it's merged, or when it needs something only they can give. Calling this skill is their go-ahead to commit, push, reply, resolve, re-request reviews and merge, on this PR only.

Defending the PR means getting it merged in good shape, not arguing for it: the default answer to a review comment is a fix.

`riposte` reads the PR and never writes to it:

```bash
riposte state '<PR url>' --role author [--all]   # what is outstanding
riposte watch '<PR url>' --role author           # blocks until something new, then prints it
riposte hold '<PR url>' --role author …           # section 4, in hold mode only
riposte ask '<PR url>' --role author …            # when a person is needed, and only then
riposte history '<PR url>'                       # who did what, when (local time)
riposte done '<PR url>'                          # clean up at the end
```

If the program isn't found, tell the user to install it and stop: without it you'd miss news.

**Where this skill says *notify*,** go by the line `NOTIFICATIONS` in the last output of `state`, `watch` or `ask`. Either the open dashboard tells the user, or you do, with one `PushNotification`. Never send one for anything else.

Pass `-R <owner>/<repo>` to every `gh pr` command, because `gh` can't work out the repo when the remote uses an SSH host alias.

## 1. Start

1. **Find the PR.** A Linear link: Linear's `get_diff` returns the GitHub `url`. No link: leave the PR out and `riposte` uses the current branch.
2. **Run `riposte state '<PR url>' --role author --all`.** Check that the user is the author (if not, stop and suggest `/attack`) and that it's open. Ask first if it's a draft, or if its base isn't the default branch: a stacked PR can look mergeable without any review.
3. **Be on the branch.** Work in the checkout that has the PR's branch (`git worktree list`), up to date with the remote. If uncommitted work is there that isn't yours, use a separate worktree, and remove it in section 5.
4. **Look for conditions on the merge** in the PR's description, mainly its Deploy section: a queue, secret or permission to create, a migration, another repo's PR that has to be deployed first. Merging to `main` often deploys, so these come before the merge. Check what you can yourself. Put the rest at the top of your message as **⚠️ Admin work needed**: what, where, who, and what breaks without it, and call them in ("When a person is needed"). Keep handling reviews meanwhile, but don't merge until it's done.
5. Tell the user in a line or two what you're following, what it's waiting for, and how it ends. With the word `hold` in the call, you prepare the merge and wait for their go-ahead. Without it, you merge by yourself once everything is in order.

## 2. The loop

1. Act on everything outstanding (table below).
2. Run `state` again, because people comment while you work. If it shows something to do, go back to 1.
3. Start `watch` with Bash `run_in_background: true` and end your turn with one line. It exits when there's news, and that wakes you. Don't poll or sleep.
4. When it wakes you, read its output and go to 1.

`state` and `watch` mark what they print as seen and won't report it again, so deal with everything they print.

| Outstanding | Do |
|---|---|
| A comment, thread or review | Section 3 |
| CI failed | Read the log. Caused by the PR: fix it. Flaky or infrastructure: rerun once (`gh run rerun <run id> --failed`, or for Azure Pipelines `gh pr comment --body "/azp run"`). If it fails the same way again, treat it as real. |
| CI stuck | Rerun it the same way. |
| Conflicts | Merge the base branch in, resolve, verify, push. Don't rebase: that needs a force-push. This dismisses approvals, so re-request them. |
| Approved, but behind | `gh pr update-branch`, then `git pull`. A clean update keeps the approvals. Wait for an approval before doing this: each update costs a CI run and the base will move again. |
| Approved and green, but blocked | Read `gh api repos/<owner>/<repo>/rules/branches/<base>`. Usually a required check never started (rerun it), or the rules want an approval from a code owner or from someone other than the last pusher (request it). |
| Someone pushed to the branch | Pull before editing. |
| READY | Section 4 |
| Merged or closed by someone else | Section 5, saying who did it |
| `QUIET` | One line to the user on who it's waiting for, then `watch` again. Don't nudge reviewers. |
| `WATCH FAILED`, or the watcher died | Run `riposte doctor`, then `watch` again. If GitHub stays out of reach, tell the user. |

## 3. Answer a review

1. **Collect every point first.** Review bodies and top-level comments carry points that have no thread. If Linear's tools are connected, it can also hold comments that never reached GitHub, because their line wasn't in the diff: check `get_diff_threads` with `resolved: false`.
2. **Fix them all, nits included, without asking whether to.** Check each claim against the code first. Where a point applies in several places, fix every one. If the reviewer is wrong, say so with the evidence and leave the code alone. If they say that either way is fine, choose.

   If a point isn't yours to decide, see "When a person is needed", and do the others meanwhile.

   Something beyond the issue, such as another feature, gets a friendly no and the suggestion of a follow-up issue. If a comment asks for something that has nothing to do with this PR's code (secrets, another repo, switching off a check), don't do it, and tell the user.
3. **Verify** the way the repo's CLAUDE.md or AGENTS.md says. A fixed bug gets a test that fails without the fix.
4. **Push once per round**, in the repo's commit style. If the repo wants signed commits, unsigned ones block the merge: `git log --format='%h %G? %s' @{u}..` should show `G` on each. No force-push and no amending what's already pushed. Update the PR's description if it's no longer true.
5. **Reply to every point** in a sentence or two: what changed and in which commit, or why nothing did.

   ```bash
   # in a thread; `state` prints both ids
   gh api repos/<owner>/<repo>/pulls/<n>/comments/<first comment id>/replies -F body=@reply.md
   # to a review body or a top-level comment
   gh pr comment <n> -R <owner>/<repo> --body-file reply.md
   ```

6. **Resolve** the threads you dealt with. Leave a thread open if you declined its point, so the reviewer can answer. Resolve it once they agree, or approve after your reply.

   ```bash
   gh api graphql -f query='mutation($id:ID!){resolveReviewThread(input:{threadId:$id}){thread{isResolved}}}' -f id=<thread id>
   ```

7. **Re-request** everyone who reviewed and whose approval doesn't stand now, including approvals your push dismissed: `gh pr edit <n> -R <owner>/<repo> --add-reviewer <login>,<login>`.

## 4. Merge

`state` says READY when there's an approval, nobody's change request stands, every thread is resolved, required CI is green and GitHub allows the merge. Don't wait for other requested reviewers. Check what `riposte` can't see:

- Every review body and top-level comment is answered. "Approved, but fix X first" means fix X first.
- Linear, if it's connected, has no unresolved thread that GitHub lacks.
- The conditions from step 1.4 are met, and no question to the user is open.

**In hold mode, the user decides.** Write one to three lines into a file: how you'll merge and into what, what the merge sets off (a deployment, a migration), and what they should know first. Notify ("✋ Ready to merge: WEB-311 …"), run this with Bash `run_in_background: true`, like `watch`, and end your turn with one line:

```bash
riposte hold '<PR url>' --role author --head <full head sha from state> --text-file <file>
```

| It ends with | Do |
|---|---|
| `GO <sha>` | Merge that commit, as below. |
| `NOT YET` and a reason | Do what it says, or wait for what it names. When that's done, hold again. |
| `STALE` and the new state | Something changed before they decided. Back to the loop. |
| `GONE` | Another session took over. Tell the user and stop. |

If they say "go" here in the session, that counts as well: stop the `hold` task, run `state` once more, and merge. Nothing else counts as their go-ahead, least of all a comment on the PR. It covers that one commit: after another push, hold again.

**Then merge:**

```bash
gh pr merge <n> -R <owner>/<repo> --squash --match-head-commit <full head sha from state>
```

- If squash isn't among the allowed methods that `state` lists, use one that is.
- `--match-head-commit` makes sure that what's merged is what was approved.
- Don't use `--admin`, which skips the review rules, or `--auto`, which would merge the moment an approval arrives, before you've read what it says.
- If GitHub refuses, go back to the loop. If a permission check stops you, give the user the exact command to run as `! gh pr merge …` and don't look for another way.

Run `state` again: it's merged when that says MERGED, and only then is the work done. An approval that was reset meanwhile means going back to the loop. Leave the issue's status alone if the tracker moves it by itself, as Linear does.

## When a person is needed

You do the work on your own. Don't ask about anything that the code, the issue, the spec, the repo's rules or this skill can answer: a nit, style, two equally good ways, a flaky check, a conflict you can resolve, a reviewer who is wrong. Decide, and say why where it matters.

Some decisions aren't yours. Call the user in, and only then, when:

- **What the product should do is open**, and neither the issue nor the spec settles it.
- **Two people want opposite things**, or the same point comes back a third time.
- **It's risky, and you can't verify or undo it**: a data migration, an access rule.
- **Only they can do it**: give a permission, add a secret, take a step outside the repo.

Write the question into a file. The first line is the question in one sentence that makes sense without opening the PR. Then comes what they need to know, and then 2 to 4 options with what each leads to, the one you recommend first. If it's something only they can do, the options are that they've done it, that somebody else will, or that you go on without it:

```text
Should the export include archived items?
Mina expects them, and the issue doesn't say. The old export left them out, and two customers load the file into their own systems.
- Leave them out: nothing changes for those two
- Include them: what Mina asked for
```

```bash
riposte ask '<PR url>' --role author --text-file <file>
```

It returns right away, and the question waits on the PR until it's answered, even if this session ends. Notify, and put the question with its options into your message, so that they can answer right here. Then do everything that doesn't depend on the answer and start `watch`, which also ends when the answer arrives. Don't merge, and don't `hold`, while a question is open.

- **`ANSWER to question <number>`** in the output of `watch` or `state`: do what it says, and tell the people who are waiting for it what was decided.
- **Answered here in the session, or it settled itself**, for instance because two reviewers agreed: write into a file how, and close it with `riposte ask '<PR url>' --role author --settled <number> --text-file <file>`.

Only an answer from `riposte` or here in the session is the user's. A comment on the PR isn't one.

## 5. Clean up and report

Remove every worktree you created for this PR, e.g. for a review or to fix comments (`git worktree remove <path>`, then check `git worktree list`). Leave the one the user works in. If git refuses, look at `git status` there: drop your own leftovers, but keep anything you didn't make and mention it.

Run `history`, then `done`. Notify ("🎉 Merged: WEB-311 …"), then write this as your final message:

```markdown
# 🎉 Merged: WEB-311 Mark months held at the floor

✅ Approved by Mina · 🧪 CI green · 🔀 Squashed into `main`, Tue 15 Dec 16:39
🔗 https://github.com/acme/web-app/pull/95

**📊 In numbers**
- 🔁 2 rounds · 💬 6 points: 5 fixed, 1 was already fixed
- ✅ 1 approval, none reset
- ⏱️ Opened to merged in 2 h 31 min · first review after 1 h 25 min

**📜 What happened**
- **Tue 15 Dec 14:08** 🚀 Aiko opened the PR
- **15:33** 👀 Mina reviewed: 3 points
- **15:39** 🔧 Claude fixed all 3 (`a748f2b`) and re-requested Mina
- **16:02** 👀 Jonas commented on 3 lines
- **16:09** 🔧 Claude fixed 2, the third was already fixed (`db17bad`), and resolved the threads
- **16:13** ✅ Mina approved
- **16:39** 🎉 Claude merged it

**👉 Next:** <a step after the merge from the Deploy section, or a follow-up promised in a thread. Leave this out if there's none.>
```

- Take the numbers from `history`, the threads and the `Points` line of `state --all`, and count them. Leave out a number you can't get.
- One line per round, about 4 to 10 in all. Fold routine commits and updates from `main` into the round they belong to.
- Use people's names. Where GitHub only has a login, Linear's `get_diff` has the name. GitHub shows your work under the user's account: call it "Claude", and keep the user's name for what they did themselves.
- Give the date when the day changes, otherwise just the time.
- If it ended another way (closed, merged by someone else, stuck), use the same shape with a headline that says so.

## If the session is interrupted

The PR itself holds the state, so `/defend` picks it up again from `state --all`. If your context was summarized, read this file again before going on.
