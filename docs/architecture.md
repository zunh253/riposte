# Tech spec

How Riposte is built, and why. What it does is in the [product spec](product.md); how it looks is in the [design spec](design.md); what could go wrong is in the [threat model](security.md).

## In short

One Go program with two faces. Opened by you, it's the dashboard. Called by the `/attack`, `/defend` and `/fleche` skills, it's a set of small commands. Both faces share the same rules and the same local database, so they always agree.

```mermaid
flowchart LR
  you([You]) --> tui[Dashboard]
  skills([Claude running<br>/attack, /defend or /fleche]) --> cli[Commands]
  tui --> rules
  cli --> rules
  rules[Rules<br>pure Go, no I/O]
  tui --> db[(SQLite)]
  cli --> db
  tui & cli -->|read only| gh[GitHub]
  tui -->|open tab, read status| host[Rex or plain terminal]
  host --> skills
```

There's no background service. While the dashboard is closed, each skill keeps following its own PR, and the database holds everything the dashboard needs when it opens again.

## Packages

| Package | Job | Kind |
|---|---|---|
| `internal/pull` | A PR, what blocks it, what's news, its rounds and progress | Rules |
| `internal/board` | What needs you, the order, the one sentence | Rules |
| `internal/alert` | What's worth an interruption, once, and as one when several come together | Rules |
| `internal/week` | Working hours, the numbers and their trends | Rules |
| `internal/gather` | Keeps the whole list fresh | Flow |
| `internal/follow` | Waiting for news on one PR | Flow |
| `internal/setup` | Proposes a configuration from what it finds | Flow |
| `internal/doctor` | Checks that all the parts work together | Flow |
| `internal/skills` | Installs the skills and notices outdated ones | Edge |
| `internal/hold` | Hold, go ahead, not yet | Flow |
| `internal/question` | Claude's questions and your answers | Flow |
| `internal/session` | Start, link and stop Claude sessions | Flow |
| `internal/weekly` | Reads past weeks, and writes the report about one | Flow |
| `internal/github` | Reads PRs, listens for events | Edge |
| `internal/host` | Opens a page in the browser and a file in your editor, shows notifications and plays sounds | Edge |
| `internal/host/rex` | Opens tabs, jumps to them and closes them, and opens pages on the device in use | Edge |
| `internal/claude` | What Claude Code's sessions are doing, background sessions, and the report's sentences | Edge |
| `internal/store` | SQLite and its migrations | Edge |
| `internal/config` | Reads and checks the config file | Edge |
| `internal/git` | The repository and branch you're in, and your clones | Edge |
| `internal/program` | Starts other programs, without a shell. Nothing else may. | Edge |
| `internal/disk` | Writes files in one step | Edge |
| `internal/clean` | Makes other people's text safe to show | Edge |
| `internal/tui` | Screens | Face |
| `internal/demo` | A made-up world behind the dashboard, for trying it out, developing it and drawing its pictures | Edge |
| `internal/cli` | Commands | Face |
| `skills/` | The skills, built into the program | Content |
| `docs/` | These pages. The one about the configuration is built into the program. | Content |
| `cmd/riposte` | Connects everything | Main |

**The one rule:** rules import nothing but the standard library and each other. Flows use edges through small interfaces that the flow itself defines. Only `cmd/riposte` knows every concrete type. A linter enforces this, so it can't erode.

The dashboard gets everything through one interface, `tui.Backend`. Behind it is either the real world or a made-up one, so every screen can be tried and tested without GitHub. Keys, clicks and taps all become one of a few actions, and a single list says which of them make sense for a PR right now. Buttons, keys and the footer go by that list, so nothing is possible in one way only.

Rules take the time as an argument and return values. That makes nearly all the behaviour testable without a network, a terminal or a clock.

## Commands

| Command | For | Does |
|---|---|---|
| `riposte [--demo]` | You | Opens the dashboard, or the same with made-up PRs |
| `riposte list [--json] [--team WEB] [--known]` | You, scripts | The same list as plain sentences |
| `riposte start attack\|defend\|fleche <pr> [--auto]` | You, scripts | What the `a`, `d` and `f` keys do |
| `riposte sessions` | You | What Claude is doing on which PR |
| `riposte go <pr>` / `stop <pr>` | You, scripts | Takes you to its session / ends it after a yes |
| `riposte week [2026-W51]` | You | Writes the weekly report |
| `riposte setup` / `doctor` | You | First run / checks that everything fits together |
| `riposte skills install\|status` | You | Puts the skills in `~/.claude/skills` |
| `riposte config docs\|path\|check` | You, skills | Explains, finds and checks the configuration, and never changes it |
| `riposte state <pr> --role …` | Skills | What's outstanding, and marks it as seen |
| `riposte watch <pr> --role …` | Skills | Waits until there's news, then prints it |
| `riposte history <pr>` | Skills | Who did what, when |
| `riposte hold <pr> --role … --head … --text-file …` | Skills | Waits for your go-ahead |
| `riposte ask <pr> --role … --text-file …` | Skills | Calls you in with a question, and returns at once |
| `riposte done <pr>` | Skills | Stops following the PR |
| `riposte alert [needed\|new\|merged]` | You | Tries out how an alert looks and sounds |
| `riposte palette list\|choose <pr>` | Rex | What its command palette shows and does |

The role is `author` for `/defend`, `reviewer` for `/attack`, and `lander` for `/fleche`, which reviews a package update and merges it as well. The role decides what's news, what a hold prepares, and what's remembered as seen. One pull request has one session at a time, whatever its role.

Output for the skills is plain text, because Claude reads it. Exit codes: `0` fine, `1` failed, `2` wrong usage, `3` needs `gh auth login`, `130` interrupted.

## How it works

### Keeping the list fresh

Asking GitHub for everything about every PR in one query costs 60 points (measured), and all your tools share 5,000 an hour. So it happens in two steps:

1. **Overview:** one query for all PRs, without comments. 3 points.
2. **Details:** only for PRs whose overview changed. 1 point each.

The overview runs every minute while the dashboard has focus and every five minutes when it doesn't, plus right away on `r`, on focus, and when a session finishes something. Resolved threads and conflicts don't show in the overview, so each refresh also reads up to four PRs again that were last read five minutes ago or more. That limits a regular hour to 420 points, however long the list is. Below 500 remaining points, refreshing slows down and the header says so.

GitHub works out late whether a branch can be merged. The list doesn't wait for that: it keeps the last answer for the same commit and asks again with the next refresh.

The last list is stored without any text that people wrote, so the dashboard and `riposte list --known` have something to show at once.

### Knowing what Claude is doing

| | In Rex | In other terminals |
|---|---|---|
| Start | `rex window new` in the repo's session | `claude --bg` in the repo's folder |
| Status | `claude agents --json`, every three seconds while visible | The same |
| Go there | Focus the tab, and switch the device in use to its session | Pause the dashboard, `claude attach`, come back after |
| Stop | Close the tab | `claude stop` |

`claude agents --json` lists the sessions in terminals as well as those in the background, says whether each is busy, idle or waiting, and for what. It takes under a tenth of a second.

A session is linked to its PR by the skill's own commands: `riposte state`, `watch` and `hold` run inside the session, so they know its tab (`REX_BLOCK`) and its ID (`CLAUDE_CODE_SESSION_ID`) and write both down. While `watch` and `hold` wait, they renew that every 30 seconds. An idle session without a fresh sign of life has stopped. That's why sessions you started by hand show up too, and why nothing depends on tab names.

| What Riposte sees | What it shows |
|---|---|
| Waiting for permission, an answer or a login | Needs you: "Claude asks …" |
| An open question from `riposte ask` | Needs you: the question, also while Claude works |
| A hold is open | Needs you: "Ready to merge" |
| Working | With Claude, and what it's doing |
| Idle, and `watch` is running | With Claude: "watching" |
| Idle, and nothing is running | Needs you: "Claude stopped" |

### Waiting for news

`watch` listens to GitHub events with `gh event listen` and also takes a full look every five minutes, because events don't cover top-level comments and resolved threads. It waits until a burst of comments has settled: one minute for an author, two and a half for a reviewer. If events aren't available, it checks every 90 seconds instead.

These rules and numbers come from the Python script that the skills used before Riposte, where they had proven themselves.

### Calling you in

The skills say when a person is needed, because that takes judgement. `riposte ask` writes the question, its options and the recommendation into the database and returns, so Claude can go on. The dashboard notices the change within half a second. Your answer takes the same way back: `riposte watch` and `hold`, which wait for news from GitHub anyway, look every two seconds and end when an answer arrives. It's printed first and then marked as told, so it arrives once, even if the session that asked is gone.

The question is a file that Claude writes: the question, what you need to know, and the options with the recommended one first. `ask` refuses a question without options, one that's too long, and anything after the options.

### The go-ahead

```mermaid
sequenceDiagram
  participant C as Claude session
  participant R as riposte hold
  participant D as Dashboard
  participant G as GitHub
  C->>R: ready at commit 3f9c2ab
  R->>D: hold (through the database)
  D->>D: you say go ahead, and confirm
  D->>R: go
  R->>G: still at 3f9c2ab and still ready?
  R->>C: GO 3f9c2ab
  C->>G: merge, only if the head is 3f9c2ab
```

If the PR changed, `hold` answers `STALE` and Claude looks again. If you sent it back, it answers `NOT YET` with your note. The commit is checked twice: by `hold`, and by GitHub during the merge itself.

While it waits for you, `hold` also watches for news like `watch` does, and ends when there's some: you'd be deciding about something else by then.

A hold belongs to a running process that renews it every 30 seconds. If the session dies, the hold disappears and the dashboard offers to start again.

### Several processes, one database

The dashboard and every following skill share one SQLite file in WAL mode. Writes are single, short transactions. Nobody keeps a transaction open while waiting for anything. The dashboard checks SQLite's change counter twice a second, which costs next to nothing and works across processes.

### Getting your attention

What's worth an alert is a rule (`internal/alert`): it takes the whole list, whatever the screen shows of it, and says which of the three reasons there are. Each has a name of its own, such as "the question of 15:02 on acme/api#121". The names of those you've been told about are in the database, so a restart or a second dashboard says nothing twice. A reason that's gone is forgotten.

Several reasons at the same moment become one alert. While you look at the dashboard, they count as told. During quiet hours they wait, and what's still true afterwards is announced then. As long as the picture isn't complete, because GitHub or Claude Code hasn't answered, nothing is decided.

**Exactly one way makes a noise**, and the dashboard picks the first one that works:

1. The terminal, if it says that it understands status reports. Rex does.
2. The tools of the system: `osascript` and `afplay` on macOS, `notify-send` and `pw-play`, `paplay` or `aplay` on Linux. Texts are passed as arguments and never as a part of a script. The sounds are made by the program itself.
3. The terminal's bell, for example over SSH, where the tools would talk to an empty room.

The number on the tab is always there, because it makes no noise: it's a part of the window's title.

Whether you look at the dashboard is something the terminal tells. For those that don't, you're there for a minute after each key.

Claude's sessions can notify you as well, also on your phone. While the dashboard is open they leave it to Riposte: its commands print who tells you, and the skills go by that. With `phone = true` both do.

### The week

**Counting is Riposte's job, and writing is Claude's.** A language model is good at sentences and unreliable at numbers.

The past comes from GitHub, so the trend is there from the first day. One search finds everything that changed in a few days and brings what happened on each PR along. For eight busy weeks that's about 25 questions, six at a time, and takes 15 to 20 seconds (measured, with 70 PRs a week). It costs up to 600 points once. Afterwards only what's new is read. Below 1,000 remaining points the past has to wait, because your list is more important.

What's stored is who did what and when, without anything that people wrote apart from titles. The numbers themselves are worked out each time.

The report:

1. Riposte writes down the facts: what was shipped and reviewed, what's stuck, what's next, and the numbers as finished sentences.
2. `claude --print` turns them into a page. It runs without tools, without your settings and without a `CLAUDE.md`, and the conversation isn't kept. So a PR title that contains an instruction can only become words on a page.
3. Every PR, link and number in its answer has to be in the facts, also the numbers written as words. Anything else is marked, and a link to anywhere else is taken out. PRs that it left out are added at the end, and so are the numbers.
4. The page becomes a file that only you can read. One that you changed is never replaced: the next one is called `2026-W51-2.md`.

If Claude doesn't answer within 45 seconds, the facts are the report.

## Data

| Table | Holds | Kept |
|---|---|---|
| `snapshots`, `refreshed` | The last known state of each PR, and when the list was last complete | Until it leaves the list |
| `seen` | What each role has already been told | Until `done` |
| `sessions` | Which Claude session belongs to which PR | 1 year |
| `holds` | Open and decided holds | 1 year |
| `stories`, `past` | What happened on your PRs and those you reviewed: who, what, when. And which time that covers. | 1 year |
| `reports` | Where each report is, and a checksum that tells whether you changed it | For good |
| `questions` | What Claude asked, and what you answered | 1 year |
| `alerted` | What you've been told about | Until it's no longer true |

Numbers are never stored, only the events behind them. If a rule changes, everything can be worked out again.

Files follow the XDG folders: `~/.config/riposte/config.toml`, `~/.local/share/riposte/riposte.db` and `~/.local/share/riposte/reports/`. Only you can read them. Comment texts aren't stored.

## Configuration

One TOML file. [Configuration](configuration.md) has every setting. The example there is read by a test, so it can't become wrong.

A typo is an error that names the line and the closest valid setting. The dashboard looks at the file twice a second while it runs, and keeps the last good configuration if the new one is broken.

There's no command that changes a setting. People and Claude both edit the file, because a program that writes TOML loses comments. The `/riposte` skill contains how to do that with care but no settings: for those it reads `riposte config docs`, which always fits the installed version.

## Rex, in depth

- **Claude's own prompts**, such as a permission, are announced by Claude Code at its own tab. Riposte doesn't repeat them there.
- **Riposte's own tab** reports through Rex's open [status protocol](https://www.superlogical.com/rex/docs/build/program-status): one record per alert, so Rex shows the mark, the count, the notification and the sound, each under your Rex settings. Riposte asks the terminal whether it understands the protocol. Any terminal that does gets the same treatment.
- **Going to a tab in another session** uses Rex's `session.select` on the device you're typing on, which Rex knows as the owner of Riposte's terminal. This needs Remote Control in Rex's settings. Without it, Riposte focuses the tab inside its session and tells you which session to open. It never changes that setting.
- **From anywhere:** `riposte setup` offers a small Lua file for a shortcut that lists what needs you in Rex's command palette. You add the line that loads it. The file only passes on what the hidden commands `riposte palette list` and `choose` answer, so it rarely changes. Going there is an action of your own device, so this works without Remote Control. While the dashboard is open the list is there at once. Otherwise it's read again first, which takes a few seconds.
- **The environment:** Rex starts programs without what your shell sets up. That's why the file names the folders of `gh`, `claude`, `rex` and `git`. When one of them moves, `riposte setup` writes it again.
- **After a restart** of Rex, the dashboard comes back by itself through the [resume protocol](https://www.superlogical.com/rex/docs/build/program-resume).

Other terminals use the same interface with Claude Code's background sessions, plus system notifications and the terminal bell.

## Choices

| # | Choice | Why | What we give up |
|---|---|---|---|
| 1 | **Go with Bubble Tea** | Everything arrives as a message: a key, a tap, an event. Clicks are built in. One binary. | Rust's stricter checks. Tests and linters cover for them. |
| 2 | **Read-only towards GitHub** | Riposte can't merge by accident or by bug. The last step before a request leaves lets only queries through, and a test proves it. | Merging needs a live Claude session. |
| 3 | **No background service** | Nothing to install, update, or debug at 2 am | Alerts stop when the dashboard is closed |
| 4 | **Call `gh`, `rex` and `claude`** instead of their APIs | They handle login, versions and protocols. Riposte never touches a token itself, apart from what `go-gh` reads from `gh`. | A process per call, a few milliseconds each |
| 5 | **Skills inside the binary** | Skill and commands always match | Editing a skill means a new build. `--from <folder>` helps while developing. |
| 6 | **Store events, not results** | Rules can change later | A little work on every start |
| 7 | **Plain SQL with sqlc** | Checked at build time, readable, no ORM | One generation step |

## Dependencies

Each one has to earn its place. These are all the direct ones:

| Module | For |
|---|---|
| `charm.land/bubbletea/v2`, `charm.land/lipgloss/v2` | The dashboard |
| `github.com/charmbracelet/x/ansi` | Measuring terminal text |
| `github.com/charmbracelet/x/term` | Whether there's a terminal at all |
| `github.com/cli/go-gh/v2` | Finds your `gh` login, also in the system's keychain |
| `modernc.org/sqlite` | SQLite without a C compiler |
| `github.com/alecthomas/kong` | Commands and flags |
| `github.com/pelletier/go-toml/v2` | The config file, with precise errors |
| `github.com/google/go-cmp` | Readable test failures (tests only) |

A new one needs a line here and a reason in its pull request.

## Code

- Errors say what was being done (`read PR acme/api#117: …`) and are handled once.
- Every goroutine has an owner, a way to stop, and is waited for.
- `context.Context` goes first and ends every wait. `Ctrl+C` leaves the terminal and the database clean.
- States are closed types, and the `exhaustive` linter makes every `switch` cover all of them.
- A missing value from GitHub becomes an explicit "unknown" at the edge. Rules never see a nil.
- No global state, no `init` functions, no `panic` outside `main`.
- Comments explain why. Names explain what.

## Tests

| Level | Covers | How |
|---|---|---|
| Rules | Every blocker, every kind of news, what needs you, and what's worth an alert | Tables of cases. 100% of branches. |
| Time | Settling, quiet periods, working hours, daylight saving | `testing/synctest`: hours pass in milliseconds |
| Edges | GitHub answers, Rex events, `claude agents` output | Recorded examples with invented names |
| Database | Several processes at once, every migration | Real files in a temporary folder |
| Screens | Each screen and state at 120, 80 and 42 columns | Golden files, reviewed like code |
| Hostile text | Escape codes, bidi tricks, odd widths | Fuzzing |
| Safety | No mutation, no shell, no secrets in logs | Tests that search for them |
| Parity | The same answer as the Python script | Both run on real PRs before the switch |

All tests run with the race detector.

## Speed

| What | Budget |
|---|---|
| Start to first screen, from stored data | 100 ms |
| Key or tap to new frame | 16 ms |
| Idle | No redraws, under 0.5% CPU |
| Memory | Under 60 MB for the dashboard, 25 MB per waiting command |
| GitHub | Under 500 points an hour |

Benchmarks cover the first two. They run in CI and fail on a clear regression.

## Tools

`mise install` sets up everything, pinned and with checksums. `mise run` lists the tasks.

| Task | Does |
|---|---|
| `check` | Everything CI does |
| `test`, `lint`, `fmt`, `spec` | One part of it |
| `dev` | Runs the dashboard on made-up data |
| `pictures` | Draws the screens for the tests and the docs again |
| `audit` | Known vulnerabilities, secrets, workflow security |
| `release`, `release-try` | Releases what's on `main`, or builds the same without releasing it |
| `generate` | Go code for the SQL queries |
| `outdated`, `update` | Shows or installs updates for modules and tools |

- **Updates:** Renovate opens one grouped pull request a week, for releases at least three days old. Security fixes come at once.
- **CI** runs `check` on every push and `audit` every morning too. Actions are pinned to commits and get read-only tokens.
- **Releases:** `mise run release 0.4.0` checks that `main` is ready and pushes a signed tag. GoReleaser then builds for macOS and Linux on Intel and ARM, with checksums and a list of contents (SBOM) for each archive. GitHub signs the result and keeps it from being changed (["immutable releases"](https://docs.github.com/en/code-security/concepts/supply-chain-security/immutable-releases)). Unlike the usual signatures, that needs no key to look after and tells nobody about a private repository. A build contains nothing of the machine it was made on, so the same tag always gives the same files.
- **Updates on your computer:** mise and Homebrew keep each version in a folder of its own and delete the old one. Whatever remembers where Riposte is, such as the shortcut in Rex, therefore gets a path that always leads to the newest version.

## Prove first

Facts this design leans on. The first group was tested on a Mac with Rex 1.0.1 and `gh` 2.107.

| Assumption | State |
|---|---|
| One Rex stream reports status changes in every session | ✅ Works |
| Rex shows status records from any program, one per PR | ✅ Works |
| `claude agents --json` also lists sessions in terminals | ✅ Works with 2.1.348. The documentation only promises background ones. |
| A new tab's session gets the ID that Riposte chose | ✅ Works. Background sessions choose their own and print it. |
| Rex knows which device uses a terminal | ✅ Its owner, in `rex session inspect` |
| Arguments with quotes, `$` and backticks reach a new tab unchanged | ✅ Works |
| The two-step refresh costs 2 points plus 1 per change | ✅ Measured |
| The rules give the same answers as the Python script | ✅ Same on 35 real PRs and on 840 made-up situations |
| `gh event listen` works for this account | ✅ Works, but it's a preview. The fallback covers its absence. |
| Taps on the phone arrive as clicks | ❓ Needs a phone |
| Terminal links open on the phone itself | ❓ Needs a phone |
| `session.select` reaches the device in use, with Remote Control on | ❓ Needs the setting. Without it, you're told which session to open. |
| A session in auto mode may merge after a "go" | ❓ Needs one real PR. Otherwise it hands you the command. |

The open ones are the first task of their release, before anything is built on them.
