# Design spec

How Riposte looks, moves and speaks. What it does is in the [product spec](product.md).

The screens below are drawn at their real character size. They're the target, not a recording: nothing here is built yet.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="images/dashboard-dark.svg">
  <img src="images/dashboard-light.svg" width="860" alt="The dashboard with its three groups and the details of the selected pull request">
</picture>

## Three rules

1. **Glance, then act.** The answer to "does anything need me?" is readable from across the desk in one second. The answer to "what exactly?" takes one more.
2. **Colour and emojis are a bonus.** They make things quicker to find. Take them all away and nothing is lost, because the words say everything.
3. **Calm by default.** Strong colour means that something needs you. Nothing blinks, spins or celebrates for longer than a glance.

## The main screen

```text
 RIPOSTE    All 3   WEB 1   API 1   KIT 1                                                      updated 8 s ago
────────────────────────────────────────────────────────────────┬──────────────────────────────────────────────
                                                                │
 🔔 NEEDS YOU  3                                                │ KIT-205 Tooltips for touch screens
                                                                │ yours · design-kit#166 · opened Mon 14 Dec
▌  design-kit#166  Tooltips for touch screens  you  ━━━━━━  4/4 │
▌  Ready to merge                                         2 min │ ✅ Approved by Mina
                                                                │ ✅ 12 checks passed
   web-app#95  Mark months held at the floor Jonas  ━━━━━━  2/4 │ ✅ 4 of 4 points resolved
   Claude asks: round up, or leave them out?             12 min │
                                                                │ HISTORY
   api#121  Rate limit the export endpoint    Mina  ━━━━━━   –  │ Mon 15:10  👀 Mina reviewed, 4 points
   Mina asked for your review                      overdue, 9 h │     15:36  🔧 Claude fixed all 4
                                                                │ Tue 09:12  💬 Mina reopened 1
 🤖 WITH CLAUDE  1                                              │     09:20  🔧 Claude fixed it
                                                                │     14:50  ✅ Mina approved
   api#117  Forecast runs apply in order      Aiko  ━━━━━━  1/3 │
   Reviewing the fixes, round 2                           3 min │ 🤖 Ready to squash 3f9c2ab into main.
                                                                │    Merging deploys to the test site.
 ⏳ WAITING  2                                                  │
                                                                │ ╭────────────────────────╮ ╭──────────────╮
   web-app#88  Faster first paint              you  ━━━━━━  3/3 │ │   g  Go ahead, merge   │ │  n  Not yet  │
   Waiting for a review from Aiko                           1 d │ ╰────────────────────────╯ ╰──────────────╯
                                                                │ ╭────────────╮ ╭─────────────╮ ╭──────────╮
   web-app#85  Keyboard shortcuts              you  ━━━━━━   –  │ │ t  Claude  │ │  o  Browser │ │ x  Stop  │
   Draft                                                    2 d │ ╰────────────╯ ╰─────────────╯ ╰──────────╯
                                                                │
 🎉 DONE TODAY   api#109  Cache the exchange rates merged 11:20 │
────────────────────────────────────────────────────────────────┴──────────────────────────────────────────────
 a attack   d defend   g go ahead   t Claude   o browser   1-9 team   / find   w week   ? help
```

- **Header:** your teams, each with the number of PRs that need you, and how fresh the data is.
- **List:** three groups, always in this order, and what was finished today. Two lines per PR: what it is, whose it is and how far it got, then what it's waiting for and how long.
- **Details:** the selected PR. What's in order and what isn't, its history in a few lines, what Claude is about to do, and the buttons.
- **Footer:** only the keys that work right now.

**The progress bar** shows resolved review points out of all. A dash means that nobody has reviewed it yet.

**Emojis** have fixed meanings, and each one stands next to its word:

| In the list | | In the details and history | |
|---|---|---|---|
| 🔔 | Needs you | 🙋 | Claude asks you something |
| | | ✅ ❌ | In order, or not |
| 🤖 | With Claude | 👀 | Someone reviewed |
| ⏳ | Waiting | 🔧 | Someone fixed or pushed |
| 🎉 | Done today | 💬 | Someone commented |
| 🧊 | Stuck, in the week | 🚀 | Merged |

In a terminal, only emojis that are always two columns wide are used. Others, such as ⚠️ or ⚔️, shift the text in some terminals.

## Sizes

The layout follows the terminal's size and changes while you resize it, or when you pick up your phone.

| Columns | Layout |
|---|---|
| 110 or more | List and details side by side |
| 70 to 109 | List on top, details below |
| 38 to 69 | One column. Opening a PR shows it full screen, with a way back |
| Under 38, or under 16 rows | A short message asking for more room |

When space runs out, things go in this order: the freshness note, the progress bar (the numbers stay), the author's name, and the end of the title. What it's waiting for is never cut: it wraps.

## On a phone

```text
 RIPOSTE                          8 s ago     ┊    ‹ Back                    design-kit#166
                                              ┊
  All 3     WEB 1     API 1     KIT 1         ┊    Tooltips for touch screens
──────────────────────────────────────────    ┊    yours · KIT-205 · round 2
 🔔 NEEDS YOU                                 ┊
                                              ┊    ✅ Approved by Mina
 design-kit#166               ━━━━━━  4/4     ┊    ✅ 12 checks passed
 Tooltips for touch screens                   ┊    ✅ 4 of 4 points resolved
 Ready to merge                     2 min     ┊
                                              ┊    🤖 Ready to squash 3f9c2ab
 web-app#95                   ━━━━━━  2/4     ┊       Merging deploys to the test site.
 Mark months held at the floor                ┊
 Claude asks: round up or not?     12 min     ┊   ╭────────────────────────────────────────╮
                                              ┊   │            Go ahead, merge             │
 api#121                      ━━━━━━   –      ┊   ╰────────────────────────────────────────╯
 Rate limit the export endpoint               ┊   ╭───────────────────╮╭───────────────────╮
 Review requested            overdue, 9 h     ┊   │      Not yet      ││       Claude      │
                                              ┊   ╰───────────────────╯╰───────────────────╯
 🤖 WITH CLAUDE                               ┊   ╭───────────────────╮╭───────────────────╮
                                              ┊   │      Browser      ││        Stop       │
 api#117                      ━━━━━━  1/3     ┊   ╰───────────────────╯╰───────────────────╯
 Forecast runs apply in order                 ┊
 Reviewing, round 2                 3 min     ┊
```

- **A card is three lines tall plus a gap**, and all of it is one target. That's roughly the size of a fingertip.
- **Buttons are three lines tall** and fill the width. No key letters, because there's no keyboard.
- **"Go ahead" sits above the rest**, away from "Stop".
- **Nothing needs a long press, a drag, a hover or a modifier key.** Scrolling works by swipe, and also by tapping `▲ more` and `▼ more` at the edges.
- **Links open on the device you're holding.** They're real terminal links, so the phone opens them in its own browser.
- **Writing is optional.** "Not yet" offers ready-made reasons (*wait for me*, *after the release*, *I want to look first*), with typing as the last choice.

## When Claude asks

Claude calls you in only when a person is really needed, so this has to be quick to understand and quick to answer.

```text

 WEB-311 Mark months held at the floor
 Jonas · web-app#95 · opened Tue 15 Dec

 🙋 Claude asks  12 min ago

 Months below 1 day: should the export round
 them up, or leave them out? The issue only
 says "show every month", and Mina and Jonas
 read that differently.

 ╭────────────────────────────────────────╮
 │     1  Round them up (recommended)     │
 ╰────────────────────────────────────────╯
 ╭────────────────────────────────────────╮
 │           2  Leave them out            │
 ╰────────────────────────────────────────╯
 ╭────────────────────────────────────────╮
 │       r  Reply in your own words       │
 ╰────────────────────────────────────────╯

 🤖 Meanwhile: checking the other 2 fixes
```

- The list shows the question itself, shortened. The PR stays under 🔔 **Needs you** until it's settled.
- The question stands on its own: what's open, and why Claude can't settle it. At most five lines, then "more".
- Up to four options, one key or tap each, with the recommended one first. `r` opens a line for your own words.
- The last line says what Claude does meanwhile, so you know whether there's a hurry.
- Claude asking for a permission or a login looks different: it says so, and the only button is "Claude", because that has to happen in its tab.

## Going ahead

The most serious button in the app, so it always asks once, and `Enter` never triggers it.

```text
╭──────────────────────────────────────────────────────╮
│                                                      │
│  Merge design-kit#166 into main?                     │
│                                                      │
│  KIT-205 Tooltips for touch screens                  │
│  3f9c2ab · squash · approved by Mina · 12 checks     │
│                                                      │
│  🤖 Merging deploys to the test site.                │
│                                                      │
│  ╭────────────────╮  ╭────────────────╮              │
│  │    y  Merge    │  │  esc  Cancel   │              │
│  ╰────────────────╯  ╰────────────────╯              │
│                                                      │
╰──────────────────────────────────────────────────────╯
```

It shows the exact commit, who approved, and whatever Claude noted from the PR, such as what a merge deploys. For an approval it shows the review text that will be posted in your name.

Afterwards the PR moves to **🎉 Done today** with its time, the number of rounds and how long it took. That's the whole celebration, plus one short sound.

## The week

```text
 WEEK 51   14 – 20 December                                   ‹ 50     52 ›
────────────────────────────────────────────────────────────────────────────

 🚀 YOUR PRS
    Merged                                 9   ▃▄▄▅▃▆▅▇   most in 8 weeks
    Open to merge, median            1 d 4 h   ▇▆▆▅▅▄▄▃   faster
    Waiting for first review             5 h   ▃▃▄▃▅▅▆▇   slower

 👀 YOUR REVIEWS
    Given                                 14   ▅▅▆▄▆▅▆▇
    Your response, median             48 min   ▇▆▅▅▃▃▂▂   faster

 🤖 CLAUDE'S SHARE
    Rounds it handled                     31   ▁▁▂▃▅▅▆▇   needed you 6×

 🧊 STUCK
    web-app#88  Faster first paint              waiting for Aiko, 4 days

 ╭──────────────────────╮ ╭────────────╮
 │ r  Write the report  │ │ esc  Back  │
 ╰──────────────────────╯ ╰────────────╯
```

Trends use words next to the bars, because "↑ 12%" doesn't say whether that's good.

## Colour

Riposte keeps your terminal's own background and picks the light or dark set to match it.

| Role | Dark | Light | Used for |
|---|---|---|---|
| Needs you | `#F5C04E` | `#855300` | Anything that waits for you |
| Claude | `#8AB4FF` | `#2456B8` | Claude at work |
| Yours | `#56D4DD` | `#0A6670` | Your own PRs |
| Others | `#FF8AD8` | `#A8207F` | Names of other authors |
| Good | `#5FD68B` | `#17703D` | Progress, passed checks, "go ahead" |
| Bad | `#FF7B72` | `#B42318` | Failures, and overdue |
| Quiet | `#9BA3AF` | `#5B6470` | Ages, labels, waiting |
| Text | `#E6E8EB` | `#1B1F24` | Everything else |

- Each one has a contrast of at least 5.3:1 on black, white and six common theme backgrounds. The minimum for readable text is 4.5:1.
- Some pairs look alike with colour blindness. That's why rule 2 exists.
- With 256 or 16 colours, the nearest one is used. With `NO_COLOR`, bold and words do the work.
- Yellow is only for "needs you". If everything is yellow, nothing is.

## Motion

- Nothing moves while nothing happens. There are no spinners, because one that runs all day drains attention and battery.
- When a PR changes its group, its row is highlighted for a second, so you can see where it went.
- `motion = false` in the config turns that off as well.

## Keys

| Key | Does | Key | Does |
|---|---|---|---|
| `↑` `↓` or `k` `j` | Move | `g` | Go ahead: merge or approve |
| `Enter` | The main button, never "go ahead" | `n` | Not yet, send it back |
| `a` / `A` | Attack: hold / auto | `t` | Go to Claude's tab |
| `d` / `D` | Defend: hold / auto | `o` | Open in the browser |
| `1`–`9`, `0` | One team, all teams | `x` | Stop the session (asks first) |
| `/` | Find | `r` | Refresh |
| `w` | The week | `?` | All keys |
| `Esc` | Back | `q` | Quit |

Everything with a key also has something to click. Keys can be changed in the config.

## States

| State | What you see |
|---|---|
| **Starting** | The last known list at once, marked "from 08:12", while fresh data loads |
| **Nothing to do** | "✨ Nobody's waiting for you." The other groups stay visible below. |
| **No PRs at all** | "No open pull requests." |
| **GitHub unreachable** | The last known list stays. The header says "offline since 14:02" in yellow. |
| **Signed out of GitHub** | What's wrong and the command that fixes it: `gh auth login` |
| **A repo without a folder** | The PR is listed as usual. Attack and defend explain which setting is missing. |
| **Claude stopped by itself** | "Claude stopped. Press Enter to look." It counts as needing you. |

An error always says what happened, what still works and what to do. Never just a code.

## Words

Short, plain, specific. Say who and what, and leave out what the screen already shows.

| Instead of | Write |
|---|---|
| PR status: CHANGES_REQUESTED (3 unresolved) | 3 points to answer |
| Awaiting reviewer action | Waiting for a review from Aiko |
| Agent blocked: permission_required | Claude asks for permission |
| Error: exec: "claude": not found | Claude Code isn't installed, or isn't on your PATH |
| 🔥 Great job, you crushed it! | Merged at 11:20, after 3 rounds and 2 days |

Names are people's own names. "Attack" and "defend" are the names of the skills and appear only as buttons and keys. They never leave your machine, so a teammate never reads that they were attacked.

## Accessibility

- Works fully by keyboard, fully by mouse, and fully by tap.
- `emoji = false` removes the emojis and keeps the words.
- `riposte list` prints the same list as plain sentences, for screen readers and scripts.
- Sounds and notifications always repeat something that's also on the screen.

## Before we call it done

Each screen is checked at 120, 80 and 42 columns, in dark and light, without colour, in Rex on a Mac and a phone, and in at least two other terminals.
