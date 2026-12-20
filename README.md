# Riposte

**Know which pull requests need you. Let Claude do the rounds.**

Riposte is a terminal dashboard for people who write and review code across several teams. It shows every PR you're part of, says in plain words what each one is waiting for, and starts Claude Code on it with one key.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/dashboard-dark.svg">
    <img src="docs/images/dashboard-light.svg" width="860" alt="The Riposte dashboard. Six open pull requests in three groups: needs you, with Claude, and waiting. The selected one is approved, has passed all checks, and is ready to merge.">
  </picture>
</p>

> [!NOTE]
> 🚧 **Nearly there.** Everything works: the dashboard, the alerts, the week and its report, the skills and the setup. Now it has to prove itself in daily use. Follow along in the [milestones](https://github.com/zunh253/riposte/milestones).

## Try it

For macOS and Linux, with [mise](https://mise.jdx.dev):

```sh
mise use -g github:zunh253/riposte
riposte --demo           # a look around with made-up pull requests, it needs nothing else
```

For the real thing, you also need the [GitHub CLI](https://cli.github.com), signed in, and [Claude Code](https://claude.com/claude-code):

```sh
riposte                  # proposes a configuration the first time, then opens the dashboard
riposte skills install   # adds /attack, /defend, /fleche and /riposte to Claude Code
riposte alert            # shows how an alert looks and sounds
```

**Update** with `mise upgrade github:zunh253/riposte`. If that brings newer skills, `riposte doctor` says so.

<details>
<summary>Without mise, or from source</summary>

- Take the archive for your system from the [releases](https://github.com/zunh253/riposte/releases) and put `riposte` into a folder of your `PATH`. On a Mac, download it with `gh release download -R zunh253/riposte`, because macOS blocks programs that a browser has downloaded and Apple hasn't checked.
- `gh release verify-asset <tag> <file> -R zunh253/riposte` checks that a file is the original one.
- From source: clone the repository, then `mise trust && mise install && mise run install` puts it into `~/.local/bin`.
- As long as the repository is private, mise needs your GitHub login to see it: `mise settings set github.credential_command 'gh auth token --hostname "$MISE_CREDENTIAL_HOST"'`.

</details>

## Make it yours

Your teams, repos, working hours, alerts and keys are in one file, `~/.config/riposte/config.toml`. You don't have to write it: `riposte setup` proposes one from your recent PRs and saves it after a yes.

```toml
owners = ["acme"]             # whose repos to look at

[[team]]
key = "WEB"                   # a tab for PRs like "WEB-311 Mark months"
repos = ["acme/web-app"]      # and for those without a key

[[repo]]
name = "acme/web-app"
folder = "~/code/web-app"     # where Claude works on it

[alerts]
quiet = "18:00-08:30"         # no notifications and sounds in the evening
```

- **Change it** in any editor. An open dashboard follows as soon as you save.
- **New repo or team?** Run `riposte setup` again. It only adds what's missing.
- **Or let Claude do it:** "add this repo to riposte" is enough, thanks to the `/riposte` skill.
- **Something's off?** `riposte config check` looks at the file and the folders, and mistakes come with their line and a suggestion.

📖 [Every setting, with its default](docs/configuration.md)

## Why

A pull request is rarely hard. It's just never finished. Someone comments, you fix it, they look again, `main` moves, CI fails, and each time it waits for someone who doesn't know that it's their turn.

Riposte always knows:

| | |
|---|---|
| 🔔 **Needs you** | Someone is waiting for you, and Riposte says for what |
| 🤖 **With Claude** | Claude is reviewing, fixing or watching for news |
| ⏳ **Waiting** | Nothing for you to do right now |
| 🎉 **Done today** | Merged since this morning |

## How it works

1. 👀 **Attack** a teammate's PR with `a`. Claude reviews it in its own tab, follows the fixes, checks every one, and stays until it's merged.
2. 🔧 **Defend** your own with `d`. Claude answers comments with fixes and asks for another look.
3. 📦 **Flèche** a package update with `f`. Claude reviews it quickly, has the bot rebase it when it conflicts, then approves and merges.
4. 🙋 **Get called in.** Claude works on its own and comes to you only when a person is really needed: a product question, two reviewers who disagree, something risky. You see the question in the list, with its recommendation.
5. ✅ **Decide.** Claude stops right before the merge or the approval and shows you exactly what will happen. You say *go ahead* or *not yet*.

You can also let Claude finish by itself. Asking first is the default, because it's your name on the approval.

## On your phone

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/phone-dark.svg">
    <img src="docs/images/phone-light.svg" width="620" alt="Riposte on a phone: the list with large rows, and one pull request with large buttons to go ahead, send it back, open Claude, open the browser, or stop.">
  </picture>
</p>

The same running dashboard, with buttons made for thumbs.

## Good to know

- ⚡ **Best in [Rex](https://www.superlogical.com/rex).** Live status from every tab, one key to get there, and notifications that open the right one. Works in other terminals as well.
- 🔔 **Three alerts, no more.** A new PR for you, a person is needed, and merged.
- 🔒 **Read-only.** Riposte can't merge, approve or comment. Only your Claude session can, after you said so.
- 🏠 **Local.** No server, no account, no analytics.
- 📦 **One small Go program.** No background service.
- 📊 **A look back.** The numbers of your week, each with a trend, and a [draft of your weekly report](docs/product.md#the-week).

## What's planned

| Version | Name | What you get |
|---|---|---|
| 0.1 | **Engine** | `/attack` and `/defend` on solid ground |
| 0.2 | **Dashboard** | What needs you, start, jump, go ahead, phone |
| 0.3 | **The week** | Your numbers and a weekly report |
| 1.0 | **Out in the open** | One command to install |

## Read more

- [Configuration](docs/configuration.md): every setting, and what to do when something's off
- [Product spec](docs/product.md): what it does, and what it won't
- [Design spec](docs/design.md): screens, colours, words
- [Tech spec](docs/architecture.md): how it's built, and why
- [Threat model](docs/security.md): what could go wrong
- [Contributing](CONTRIBUTING.md): set up in one minute

---

*Riposte: a quick, clever reply.*
