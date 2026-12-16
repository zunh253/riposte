# Riposte 🤺

**Your pull requests are a duel. Riposte tells you when it's your move.**

A terminal dashboard for everyone who writes code, reviews code, and forgets which of the two they were doing. It shows every PR you're part of, says who has to do what next, and sends in Claude Code to attack or defend with one key.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/dashboard-dark.svg">
    <img src="docs/images/dashboard-light.svg" width="860" alt="The Riposte dashboard. Six pull requests in three groups: your move, Claude's move and their move. The selected one leads 4 to 1, is approved and green, and waits for the final touch.">
  </picture>
</p>

> [!NOTE]
> **En garde, but not fencing yet.** The specs are done and the code comes next. The pictures show the plan, not the program. Follow along in the [milestones](https://github.com/zunh253/riposte/milestones).

## The idea

A pull request is never hard, just never finished. Someone comments. You fix it. They look again. `main` moves. CI sulks. And every time, it waits for the one person who forgot that it was their turn.

Riposte keeps score, so you don't have to.

| | |
|---|---|
| 🟡 **Your move** | Someone waits for you, and Riposte says for what |
| 🔵 **Claude's move** | Claude is reviewing, fixing or keeping watch |
| ⚪ **Their move** | Nothing to do. Go build something. |

## How a bout goes

1. 🗡️ **Attack** a teammate's PR with `a`. Claude reviews it in its own tab, follows the fixes and checks every one.
2. 🛡️ **Defend** your own with `d`. Claude answers comments with fixes and asks for another look.
3. 🤺 **Make the final touch.** Claude stops right before the merge or approval. You look, you press `f`, and it's done. Or you send it back: *not yet*.

You can also let Claude finish by itself. Hold is the default, because your name is on it.

## It's a game, too

Fix what a reviewer found and you score a **touch**. Answer a whole review within the hour and it's a **riposte**. Keep everyone from waiting on you, and your **streak** grows. Win without a single touch against you for a **clean bout**.

You always play against the PR, never against the person. Counting comments doesn't score, so nitpicking doesn't pay. And if you'd rather work in silence, one setting turns the game off.

## On your phone

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/phone-dark.svg">
    <img src="docs/images/phone-light.svg" width="620" alt="Riposte on a phone: the list with large rows, and one pull request with large buttons for the final touch, not yet, go to tab, browser and stop.">
  </picture>
</p>

Same dashboard, same session, thumb-sized buttons. Approve from the sofa.

## Good to know

- **Best friends with [Rex](https://www.superlogical.com/rex):** live status from every tab, one key to jump there, notifications that open the right one. Works in other terminals as well.
- **Read-only:** Riposte can't merge, approve or comment. Only your Claude session can, after you said so.
- **Nothing leaves your computer:** no server, no account, no analytics.
- **One small Go program.** No background service, no `node_modules`.

## What's planned

| Version | Name | What you get |
|---|---|---|
| 0.1 | **Engine** | `/attack` and `/defend` on solid ground |
| 0.2 | **Dashboard** | Whose move, start, jump, final touch, phone |
| 0.3 | **The duel** | Touches, ripostes, streaks, result cards |
| 0.4 | **The week** | Your numbers, and a weekly report that writes itself (almost) |
| 1.0 | **Out in the open** | One command to install |

## Read more

- [Product spec](docs/product.md): what it does, and what it won't
- [Design spec](docs/design.md): screens, colours, words
- [Tech spec](docs/architecture.md): how it's built, and why
- [Threat model](docs/security.md): what could go wrong
- [Contributing](CONTRIBUTING.md): set up in one minute

<p align="center"><br>In fencing, a riposte is the strike right after a parry.<br>In conversation, it's a quick and clever reply.<br>In code review, it's both.</p>
