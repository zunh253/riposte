# Design spec

How Riposte looks, moves and speaks. What it does is in the [product spec](product.md).

The screens below are drawn at their real character size. They're the target, not a recording: nothing here is built yet.

## Three rules

1. **Glance, then act.** The answer to "does anything need me?" is readable from across the desk in one second. The answer to "what exactly?" takes one more.
2. **Colour is a bonus.** Every status has a symbol and words. Take all colour away and nothing is lost.
3. **The game gets out of the way.** It may be loud for a second when something good happens. It never delays a key press or hides a fact.

## The main screen

```text
 RIPOSTE    All 3   WEB 1  API 1  KIT 1                          ▮▮▮▮▮▮▮▮▮▮▮▮ 12-day streak   updated 8 s ago
────────────────────────────────────────────────────────────────┬─────────────────────────────────────────────
                                                                │
 YOUR MOVE  3                                                   │ KIT-205 Tooltips for touch screens
                                                                │ design-kit#166 · yours · since Mon 14 Dec
▌● design-kit#166  Tooltips for touch screens     defend  4 : 1 │
▌  Ready to merge, waiting for your final touch           2 min │      YOU     4 : 1     THE PR
                                                                │     ●●●●             ●
 ● web-app#95  Mark months held at the floor      attack  2 : 0 │
   Jonas pushed fixes, 2 must-fixes to check             40 min │ 1  Mina reviewed: 3 points
                                                                │    Riposte! All 3 answered in 26 min
 ● api#121  Rate limit the export endpoint        attack  – : – │ 2  Mina reopened 1 point
   Mina asked for your review                               3 h │    Claude fixed it
                                                                │ 3  Mina approved
 CLAUDE'S MOVE  1                                               │
                                                                │ ✓ approved   ✓ CI green   ✓ all resolved
 ◐ api#117  Forecast runs apply in order          attack  1 : 0 │
   Re-reviewing, round 2                                  3 min │ Claude will squash 3f9c2ab into main.
                                                                │
 THEIR MOVE  2                                                  │ ╭───────────────────────╮ ╭──────────────╮
                                                                │ │     f  Final touch    │ │  n  Not yet  │
 ○ web-app#88  Faster first paint                 defend  3 : 0 │ ╰───────────────────────╯ ╰──────────────╯
   Waiting for a review from Aiko                           1 d │ ╭──────────────╮ ╭────────────╮╭─────────╮
                                                                │ │ t  Go to tab │ │ o  Browser ││ x  Stop │
 ○ web-app#85  Keyboard shortcuts                 defend  – : – │ ╰──────────────╯ ╰────────────╯╰─────────╯
   Draft                                                    2 d │
────────────────────────────────────────────────────────────────┴─────────────────────────────────────────────
 a attack   d defend   f final touch   t tab   o browser   1-9 team   / find   w week   ? help
```

- **Header:** your teams, each with the number of PRs where it's your move. The streak. How fresh the data is.
- **List:** three groups, always in this order. Two lines per PR: what it is, and what it's waiting for. The score sits on the right.
- **Bout panel:** the selected PR. The score, the rounds, what still blocks the merge, what Claude is about to do, and the buttons.
- **Footer:** only the keys that work right now.

**Lamps** show whose move it is, like the lamps on a fencing scoring machine:

| Lamp | Meaning |
|---|---|
| `●` | Your move |
| `◐` | Claude's move |
| `○` | Their move |

## Sizes

The layout follows the terminal's size and changes while you resize it, or when you pick up your phone.

| Columns | Layout |
|---|---|
| 110 or more | List and bout panel side by side |
| 70 to 109 | List on top, bout panel below |
| 38 to 69 | One column. Opening a PR shows it full screen, with a way back |
| Under 38, or under 16 rows | A short message asking for more room |

When space runs out, things go in this order: the freshness note, the streak's bars, the word "attack" or "defend", and the end of the title. What it's waiting for is never cut: it wraps.

## On a phone

```text
 RIPOSTE                      ▮▮▮ 12 days     ┊    ‹ Back                    design-kit#166
                                              ┊
  All 3    WEB 1    API 1    KIT 1            ┊    Tooltips for touch screens
──────────────────────────────────────────    ┊    KIT-205 · yours · round 3
 YOUR MOVE                                    ┊
                                              ┊         YOU    4 : 1    THE PR
 ● design-kit#166                   4 : 1     ┊        ●●●●           ●
   Tooltips for touch screens                 ┊
   Ready to merge                   2 min     ┊    ✓ approved  ✓ CI  ✓ all resolved
                                              ┊
 ● web-app#95                       2 : 0     ┊    Claude will squash 3f9c2ab into main.
   Mark months held at the floor              ┊
   2 must-fixes to check           40 min     ┊   ╭────────────────────────────────────────╮
                                              ┊   │              Final touch               │
 ● api#121                          – : –     ┊   ╰────────────────────────────────────────╯
   Rate limit the export endpoint             ┊   ╭───────────────────╮╭───────────────────╮
   Review requested                   3 h     ┊   │      Not yet      ││     Go to tab     │
                                              ┊   ╰───────────────────╯╰───────────────────╯
 CLAUDE'S MOVE                                ┊   ╭───────────────────╮╭───────────────────╮
                                              ┊   │      Browser      ││        Stop       │
 ◐ api#117                          1 : 0     ┊   ╰───────────────────╯╰───────────────────╯
   Forecast runs apply in order               ┊
   Re-reviewing, round 2            3 min     ┊
```

- **A card is three lines tall plus a gap**, and all of it is one target. That's roughly the size of a fingertip.
- **Buttons are three lines tall** and fill the width. No key letters, because there's no keyboard.
- **The final touch sits above the rest**, away from "Stop".
- **Nothing needs a long press, a drag, a hover or a modifier key.** Scrolling works by swipe, and also by tapping `▲ more` and `▼ more` at the edges.
- **Links open on the device you're holding.** They're real terminal links, so the phone opens them in its own browser.
- **Writing is optional.** "Not yet" offers ready-made reasons (*wait for me*, *after the release*, *I want to look first*), with typing as the last choice.

## The final touch

The most serious button in the app, so it always asks once, and `Enter` never triggers it.

```text
╭──────────────────────────────────────────────────────╮
│                                                      │
│  Merge design-kit#166 into main?                     │
│                                                      │
│  KIT-205 Tooltips for touch screens                  │
│  3f9c2ab · squash · approved by Mina · CI green      │
│                                                      │
│  Claude noted: merging deploys to the test site.     │
│                                                      │
│  ╭────────────────╮  ╭────────────────╮              │
│  │    y  Merge    │  │  esc  Cancel   │              │
│  ╰────────────────╯  ╰────────────────╯              │
│                                                      │
╰──────────────────────────────────────────────────────╯
```

It shows the exact commit, who approved, and whatever Claude noted from the PR, such as what a merge deploys. For an approval it shows the review text that will be posted in your name.

## When it ends

```text
╭────────────────────────────────────────────╮
│                                            │
│                T O U C H É                 │
│                                            │
│          design-kit#166 is merged          │
│                                            │
│           YOU    4 : 1    THE PR           │
│                                            │
│       3 rounds · 1 riposte · 2 days        │
│                                            │
│           Day 12 of your streak            │
│                                            │
╰────────────────────────────────────────────╯
```

The lamps flash, the word lands, the card stays until the next key. All of it within a second, and any key skips it.

| Moment | Screen | Sound |
|---|---|---|
| Your move | The lamp blinks twice, then stays lit | A short double tap |
| A touch for you | The score counts up, a dot lights | None |
| Riposte | "Riposte!" beside the round | None |
| Merged or approved | Result card | Blades meeting, once |
| Clean bout | Result card with a gold frame | The same, with a ring |

## The week

```text
 WEEK 51   14 – 20 December                                 ‹ 50     52 ›
──────────────────────────────────────────────────────────────────────────

 YOUR PRS
  Merged                                 9   ▃▄▄▅▃▆▅▇   most in 8 weeks
  Open to merge, median            1 d 4 h   ▇▆▆▅▅▄▄▃   faster
  Waiting for first review             5 h   ▃▃▄▃▅▅▆▇   slower

 YOUR REVIEWS
  Given                                 14   ▅▅▆▄▆▅▆▇
  Your response, median             48 min   ▇▆▅▅▃▃▂▂   faster

 CLAUDE'S SHARE
  Rounds it handled                     31   ▁▁▂▃▅▅▆▇   needed you 6×

 STUCK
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
| Your move | `#F5C04E` | `#855300` | Anything that waits for you |
| Claude | `#8AB4FF` | `#2456B8` | Claude at work |
| Attack | `#FF8AD8` | `#A8207F` | The word "attack" |
| Defend | `#56D4DD` | `#0A6670` | The word "defend" |
| Good | `#5FD68B` | `#17703D` | Touches for you, checks that passed |
| Bad | `#FF7B72` | `#B42318` | Touches against you, failures |
| Quiet | `#9BA3AF` | `#5B6470` | Ages, labels, their move |
| Text | `#E6E8EB` | `#1B1F24` | Everything else |

- Each one has a contrast of at least 5.3:1 on black, white and six common theme backgrounds. The minimum for readable text is 4.5:1.
- Attack and defend look alike with red-green colour blindness, as do a few other pairs. That's why rule 2 exists.
- With 256 or 16 colours, the nearest one is used. With `NO_COLOR`, bold and symbols do the work.
- A screen uses yellow only for "your move". If everything is yellow, nothing is.

## Motion

- At most one second, one thing at a time, and only as a reaction to something real.
- Input always works during an animation.
- Nothing moves while nothing happens. The "working" lamp is still, because a spinner that runs all day drains attention and battery.
- `motion = "off"` in the config replaces every animation with its last frame.

## Keys

| Key | Does | Key | Does |
|---|---|---|---|
| `↑` `↓` or `k` `j` | Move | `f` | Final touch |
| `Enter` | The main button, never the final touch | `n` | Not yet, send it back |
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
| **Nothing to do** | "Nobody's waiting for you. Sheathe the blade and go build something." |
| **No PRs at all** | "No open bouts." |
| **GitHub unreachable** | The last known list stays. The header says "offline since 14:02" in yellow. |
| **Signed out of GitHub** | What's wrong and the command that fixes it: `gh auth login` |
| **A repo without a folder** | The PR is listed as usual. Attack and defend explain which setting is missing. |
| **Claude stopped by itself** | "Claude stopped. Press Enter to look." It counts as your move. |

An error always says what happened, what still works and what to do. Never just a code.

## Words

Short, plain, specific. Say who and what, and leave out what the screen already shows.

| Instead of | Write |
|---|---|
| PR status: CHANGES_REQUESTED (3 unresolved) | 3 points to answer |
| Awaiting reviewer action | Waiting for a review from Aiko |
| Agent blocked: permission_required | Claude asks for permission |
| Error: exec: "claude": not found | Claude Code isn't installed, or isn't on your PATH |
| You beat Jonas 4 : 1! | You 4 : 1 the PR |

Fencing words are only used for game things: bout, round, touch, riposte, clean bout, final touch. The help screen explains them. Names are people's own names, and the word "attack" never leaves your machine.

## Accessibility

- Works fully by keyboard, fully by mouse, and fully by tap.
- Symbols are single characters that every terminal font has. `symbols = "ascii"` switches to `*`, `~` and `-`.
- `riposte list` prints the same list as plain sentences, for screen readers and scripts.
- Sounds and notifications always repeat something that's also on the screen.

## Before we call it done

Each screen is checked at 120, 80 and 42 columns, in dark and light, without colour, in Rex on a Mac and a phone, and in at least two other terminals.
