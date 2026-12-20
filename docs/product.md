# Product spec

What Riposte is, who it's for, and how it should behave. The exact behaviour, with testable scenarios, is in [`openspec/`](../openspec). How it looks is in the [design spec](design.md), and how it's built is in the [tech spec](architecture.md).

## The problem

A pull request is rarely hard. It's just never finished. Someone comments, you fix it, they look again, the branch falls behind, CI goes red, and it all waits for whoever forgot it was their turn. Do that across several teams, as both author and reviewer, and most of the day goes into checking whose turn it is.

Three Claude Code skills already do the legwork:

- **`/defend`** takes your own PR from "in review" to merged: it answers comments with fixes, asks for another look, and merges.
- **`/attack`** takes a teammate's PR from "please review" to merged: it reviews, follows the fixes, approves, and approves again if something new comes in. The author merges.
- **`/fleche`** takes a package update by Renovate, Dependabot or another bot to merged: a quick review, the bot rebases it when it conflicts, then it approves and merges. Nobody else would.

What's missing is the overview. Which PRs need me? Is Claude already on it? Did it stop to ask me something?

## What Riposte is

A terminal dashboard that shows every PR you're part of, says which ones need you and why, and starts `/attack`, `/defend` or `/fleche` with one key. Claude does the rounds, you make the decisions.

A *riposte* is a quick, clever reply. That's what a good answer to a code review is, too.

## Who it's for

One developer who works across several teams and repos, keeps Claude Code open all day, and lives in a terminal, ideally [Rex](https://www.superlogical.com/rex). It's a personal tool: no server, no accounts, no team features.

## Principles

1. **What needs me?** Every screen answers this first. Everything else stays quiet.
2. **You decide.** Riposte starts nothing, merges nothing and approves nothing unless you pressed the key for it.
3. **Plain words.** A status is a sentence that a colleague would say, not a code.
4. **Professional, not dull.** Colour and emojis help you find things faster. They never replace a fact.
5. **Best in Rex, good anywhere.** Rex gets the deepest integration. Every feature still works in other terminals.
6. **Your data stays here.** Everything is stored on your machine. Riposte sends nothing anywhere, apart from asking GitHub for your PRs and Claude for a report draft.

## What needs you

Each open PR is in exactly one of three groups.

| Group | Meaning | Examples |
|---|---|---|
| 🔔 **Needs you** | It waits for you | Review requested. Fixes to check. Comments to answer. CI failed. Claude asks a question. Ready to merge. |
| 🤖 **With Claude** | A Claude session is on it | Reviewing. Fixing comments. Watching for news. |
| ⏳ **Waiting** | It waits for someone or something else | Waiting for a review. The author is fixing. CI is running. It's a draft. |

What needs you comes first, with the longest wait on top. Each PR gets one sentence that says what it's waiting for, and for how long. When something has waited for you longer than your own response target (eight working hours unless you change it), it's marked as **overdue**.

Each PR also shows its **progress**: how many review points are resolved, out of how many.

A short fourth group, 🎉 **Done today**, lists what was merged since this morning, your own PRs and those you reviewed. It's a nice thing to see at the end of a day, and each one can be selected to look back at its history.

The list holds your own open PRs, those where your review is requested, and those you reviewed that are still open. Other people's PRs that don't involve you are left out.

## Teams

A PR belongs to a team by the issue key in its title (`WEB-123: …`), or by its repo when there's no key. The header shows each team with the number of PRs that need you, and one key narrows everything to that team. A team can have its own defaults, such as whether Claude waits for your go-ahead.

## Attack, defend and flèche

- **Attack** works on a teammate's PR, **defend** on your own. Only the one that fits is offered.
- **Flèche** works on a package update that a bot opened. It's the main button there, and attack is offered too, for an update that deserves a real review.
- Starting opens a Claude session in the right folder. In Rex it's a tab in that repo's session, elsewhere a Claude background session.
- Claude then works on its own, as the skill says. It doesn't ask about every step.
- A session stays on the PR until it's merged, because an approval can be reset. Then it reports in numbers: rounds, points, approvals, and how long it took.
- One PR has at most one session at a time. If there is one, the key takes you to it instead.
- Sessions you started by hand show up as well, as long as they use the skills.

### When Claude calls you in

Some decisions aren't Claude's to make. It calls you in when:

- it's open what the product should do, and neither the issue nor the spec settles it
- two people want opposite things, or the same point comes back a third time
- something is risky and can't be verified or undone, like a data migration
- only you can do it, like adding a secret
- an update can't be merged without a change of its own, so someone should review that change, or you decide to merge anyway

Everything else it handles itself: nits, style, flaky checks, a reviewer who's wrong.

The PR then moves to 🔔 **Needs you** and shows the question itself. In the details you see the options and what Claude recommends, and answer with one key or one tap, or in your own words. Meanwhile Claude goes on with everything that doesn't depend on it.

### Your go-ahead

Merging and approving carry your name, so you choose who does the last step each time you start:

| Start | What happens at the end |
|---|---|
| **Hold** (`a` / `d` / `f`, the default) | Claude does everything up to "ready", then waits. You see what it's about to do and give the go-ahead. |
| **Auto** (`A` / `D` / `F`) | Claude merges or approves by itself, as the skills do when you type them. |

On an update, one go-ahead covers both the approval and the merge.

While Claude holds, you can say "go ahead", or "not yet" with a note ("wait for the release on Thursday"). If the PR changes in the meantime, the hold is lifted and Claude looks again, so you never approve something you haven't seen.

Riposte itself never writes to GitHub. It tells the Claude session to go ahead, and the session does the rest.

## Getting your attention

Three things are worth an interruption:

- 👀 **New:** someone else's PR appears in your list.
- 🙋 **A person is needed:** Claude calls you in, waits for your go-ahead, asks for a permission, or stopped before it was done.
- 🎉 **Merged:** one of your PRs, or one you reviewed, went in.

Everything else is silent. Failed checks, comments and pushes only change the list.

Each comes once, as a mark on the tab, a notification and a short sound. The last two can be switched off, and quiet hours silence them. In Rex, all three come from Rex's own settings, so clicking a notification opens the right tab and nothing fires twice.

## On a phone

Rex's phone app shows the same terminal as your computer, so Riposte has to work there too. The phone is for a quick look and a quick decision: what needs me, read it, give the go-ahead, send it back, start a session. Everything on that list works with taps alone, in portrait, without a keyboard. Metrics and settings may be less comfortable.

## The week

A second screen with the numbers of your week:

- **Yours:** merged per team, time from ready to merged, time waiting for the first review, rounds until the merge.
- **Reviews:** how many you gave, and how fast you answered.
- **Claude's share:** rounds it handled, and how often it needed you.
- **Stuck:** what has been quiet too long, and who it waits for.

Each number shows the last eight weeks as a trend. People appear only as "who it waits for", never in a ranking.

How it's counted:

- **Only your working hours count**, as set in the configuration. A PR that was ready on Friday at 16:00 and merged on Monday at 10:00 took two hours.
- **Times are medians**, so one PR that waited over the holidays doesn't colour the whole week. A PR belongs to the week in which it was merged, and a wait to the week in which it ended.
- **Drafts don't wait.** The time while a PR was a draft or closed is left out.
- **A round** is when somebody raised points and the author did something about them. Remarks by bots count, because they take the same work. But a bot isn't a first review.
- **Your answer is timed from a request with your name on it.** A request to a whole team has nobody's clock running.
- **Better or worse** is said from three PRs in a week on, and when the number differs by a fifth from what's usual for you.
- **Claude's share** are the rounds and reviews that happened while a session was on the PR.

**The weekly report** is a one-page draft for yourself: shipped, reviewed, stuck, next. On Friday afternoon Riposte says it's time, and one key writes it. Riposte collects the facts, Claude writes the sentences, and you edit the file. Whatever Claude wrote that isn't in the facts is marked for you to check, and what it forgot is added. Nothing is ever sent. Without Claude you still get the facts.

## First run

`riposte setup` finds your repos, folders and Rex sessions, proposes a configuration and asks before saving it. It also installs the skills. From install to a working dashboard should take under two minutes.

## What it won't do

- Review code or fix comments itself. That's the skills' job.
- Write to GitHub or Linear.
- Show PRs that don't involve you, or anyone else's statistics.
- Run in the background when it's closed. The skills keep going by themselves.
- Support GitLab, Bitbucket or GitHub Enterprise Server.
- Windows. macOS comes first, Linux should work.

## How we know it works

- You stop opening GitHub to check what's waiting for you.
- No PR waits on you for more than a working day without you knowing it.
- You open it in the morning without being reminded.

## Releases

| Version | Name | You can… |
|---|---|---|
| **0.1** | Engine | Use `/attack` and `/defend` on Riposte's own commands, without the Python script |
| **0.2** | Dashboard | See what needs you, start, jump and give the go-ahead, on computer and phone |
| **0.3** | The week | See your numbers and write the weekly report |
| **1.0** | Out in the open | Install it with one command |
