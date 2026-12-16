# Product spec

What Riposte is, who it's for, and how it should behave. The exact behaviour, with testable scenarios, is in [`openspec/`](../openspec). How it looks is in the [design spec](design.md), and how it's built is in the [tech spec](architecture.md).

## The problem

A pull request is rarely hard. It's just never finished. Someone comments, you fix it, they look again, the branch falls behind, CI goes red, and it all waits for whoever forgot it was their turn. Do that across several teams, as both author and reviewer, and most of the day goes into checking whose turn it is.

Two Claude Code skills already do the legwork:

- **`/defend`** takes your own PR from "in review" to merged: it answers comments with fixes, asks for another look, and merges.
- **`/attack`** takes a teammate's PR from "please review" to approved: it reviews, follows the fixes, and approves.

What's missing is the overview. Which PRs need me? Is Claude already on it? Did it stop to ask me something?

## What Riposte is

A terminal dashboard that shows every PR you're part of, says whose move it is, and starts `/attack` or `/defend` with one key. You stay in control, Claude does the rounds, and the whole thing plays like a fencing match.

In fencing, a *riposte* is the strike you make straight after a parry. In conversation, it's a quick, clever reply. Both describe a good answer to a code review.

## Who it's for

One developer who works across several teams and repos, keeps Claude Code open all day, and lives in a terminal, ideally [Rex](https://www.superlogical.com/rex). It's a personal tool: no server, no accounts, no team features.

## Principles

1. **Whose move is it?** Every screen answers this first. Anything that doesn't need you stays quiet.
2. **You hold the blade.** Riposte starts nothing, merges nothing and approves nothing unless you pressed the key for it.
3. **Plain words beat theme words.** The fencing is for fun. A status always says what's going on in ordinary English.
4. **You play against the PR, never against the person.** No comparing people, no counting comments.
5. **Best in Rex, good anywhere.** Rex gets the deepest integration. Every feature still works in other terminals.
6. **Your data stays here.** Everything is stored on your machine. Riposte sends nothing anywhere, apart from asking GitHub for your PRs and Claude for a report draft.

## Whose move

Each PR is in exactly one of three groups.

| Group | Meaning | Examples |
|---|---|---|
| **Your move** | It waits for you | Review requested. Fixes to check. Comments to answer. CI failed. Claude asks a question. Ready for your final touch. |
| **Claude's move** | A Claude session is on it | Reviewing. Fixing comments. Watching for news. |
| **Their move** | It waits for someone or something else | Waiting for a review. The author is fixing. CI is running. It's a draft. |

"Your move" comes first, with the longest wait on top. Each PR gets one sentence saying what it's waiting for, and for how long.

The list holds your own open PRs, those where your review is requested, and those you reviewed that are still open. Other people's PRs that don't involve you are left out.

## Teams

A PR belongs to a team by the issue key in its title (`WEB-123: …`), or by its repo when there's no key. The header shows each team with the number of PRs where it's your move, and one key narrows everything to that team. A team can have its own defaults, such as who makes the final touch.

## Attack and defend

- **Attack** works on a teammate's PR, **defend** on your own. Only the one that fits is offered.
- Starting opens a Claude session in the right folder. In Rex it's a tab in that repo's session, elsewhere a Claude background session.
- One PR has at most one session at a time. If there is one, the key takes you to it instead.
- Sessions you started by hand show up as well, as long as they use the skills.

### The final touch

Merging and approving carry your name, so you choose who does the last step each time you start:

| Start | What happens at the end |
|---|---|
| **Hold** (`a` / `d`, the default) | Claude does everything up to "ready", then waits. You see what it's about to do and press the key. |
| **Auto** (`A` / `D`) | Claude merges or approves by itself, as the skills do when you type them. |

While Claude holds, you can make the final touch, or send it back with a note ("wait for the release on Thursday"). If the PR changes in the meantime, the hold is lifted and Claude looks again, so you never approve something you haven't seen.

Riposte itself never writes to GitHub. It tells the Claude session "go", and the session does the rest.

## Getting your attention

Only for "your move", and once per reason:

- **The tab** shows a "needs you" mark with a count.
- **A notification** names the PR and what it needs.
- **A sound**: one for "your move", another for a merge.

Each can be switched off, and quiet hours silence the last two. In Rex, all three come from Rex's own settings, so clicking a notification opens the right tab and nothing fires twice.

## On a phone

Rex's phone app shows the same terminal as your computer, so Riposte has to work there too. The phone is for a quick look and a quick decision: what needs me, read it, make the final touch, send it back, start a session. Everything on that list works with taps alone, in portrait, without a keyboard. Metrics and settings may be less comfortable.

## The duel

Each PR is a **bout** between you and the PR. Points are **touches**, and they reward outcomes only:

| | You score when | The PR scores when |
|---|---|---|
| **Defending** | A review point is answered and its thread resolved | A point you had resolved is reopened, or your push turns required CI red |
| **Attacking** | A must-fix you raised is resolved by a later commit | It's merged while a must-fix of yours is still open |

- A **round** is one exchange: a review and the answer to it.
- A **riposte** is a round in which you answered every point within one working hour. It gets a mark of its own.
- A bout ends with a **result card**. With no touches against you, it's a **clean bout**.
- Nits and questions never score. Neither does the number of comments.

The **streak** counts working days in a row on which nobody waited for you longer than your own response target (eight working hours unless you change it). Weekends and days off don't break it, and a day without PRs neither adds nor breaks.

Claude's work counts as yours: you're a team. The whole game can be switched off, and nothing else changes.

## The week

A second screen with the numbers behind the feeling:

- **Yours:** merged per team, time from open to merge, time waiting for the first review.
- **Reviews:** how many you gave, how fast you answered, rounds until approval.
- **Claude's share:** rounds it handled, and how often it needed you.
- **Stuck:** what has been quiet too long, and who it waits for.

Each number shows the last eight weeks as a trend. People appear only as "who it waits for", never in a ranking.

**The weekly report** is a one-page draft for yourself: shipped, reviewed, stuck, next. On Friday afternoon Riposte says it's time, and one key writes it. Riposte collects the facts, Claude writes the sentences, and you edit the file. Nothing is ever sent. Without Claude you still get the facts.

## First run

`riposte setup` finds your repos, folders and Rex sessions, proposes a configuration and asks before saving it. It also installs the two skills. From install to a working dashboard should take under two minutes.

## What it won't do

- Review code or fix comments itself. That's the skills' job.
- Write to GitHub or Linear.
- Show PRs that don't involve you, or anyone else's statistics.
- Run in the background when it's closed. The skills keep going by themselves.
- Support GitLab, Bitbucket or GitHub Enterprise Server.
- Windows. macOS comes first, Linux should work.

## How we know it works

- You stop opening GitHub to check whose turn it is.
- No PR waits on you for more than a working day without you knowing it.
- You open it in the morning without being reminded.

## Releases

| Version | Name | You can… |
|---|---|---|
| **0.1** | Engine | Use `/attack` and `/defend` on Riposte's own commands, without the Python script |
| **0.2** | Dashboard | See whose move it is, start, jump, hold and finish, on computer and phone |
| **0.3** | The duel | Play: bouts, touches, ripostes, streaks, result cards |
| **0.4** | The week | See your numbers and write the weekly report |
| **1.0** | Out in the open | Install it with one command |
