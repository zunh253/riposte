# Design spec

How Riposte looks, moves and speaks. What it does is in the [product spec](product.md).

The pictures are drawn by the program itself, with made-up pull requests. `riposte --demo` shows the same thing live.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="images/dashboard-dark.svg">
  <img src="images/dashboard-light.svg" width="860" alt="The dashboard with its three groups and the details of the selected pull request">
</picture>

## Three rules

1. **Glance, then act.** The answer to "does anything need me?" is readable from across the desk in one second. The answer to "what exactly?" takes one more.
2. **Colour and emojis are a bonus.** They make things quicker to find. Take them all away and nothing is lost, because the words say everything.
3. **Calm by default.** Strong colour means that something needs you. Nothing blinks, spins or celebrates for longer than a glance.

## The main screen

- **Header:** your teams, each with the number of PRs that need you, and how fresh the data is: "up to date", or "updated 4 min ago" when it's getting old. The line below is thick under the chosen team.
- **List:** three groups, always in this order, and what was finished today.
- **Details:** the selected PR. A small table of what's in order and what isn't, what Claude is about to do, the history in a few lines with the newest on top, and the buttons. Only the most likely button has a coloured border.
- **Footer:** only the keys that work right now. What you can do with the selected PR stands on its buttons, with the keys.

**A row** has two lines and two clean edges. On the left are the title and what it's waiting for, so you can read down one column. On the right are the facts: how far it got and for how long, then whose it is, the repo and the number. Nothing that's the same in every row is written down: a PR without a name is yours, and one without a progress bar hasn't been reviewed yet. The bar shows resolved review points out of all.

**Done today** shows the newest five, because after a good day it's longer than everything that's still open. `m` shows the rest. `↓` goes on from the last open PR into this group, and the details then say when and by whom it was merged, what it took, and what happened before. One line each is enough here, because it's calmer than what's still open.

**The tab** is called "🤺 (2) Riposte" when two PRs wait for you. Rex draws its own icon before that, the same one for every program that it doesn't know, and a program can't change it. The fencer is what you look for.

**Emojis** have fixed meanings, and each one stands next to its word:

| In the list | | In the details and history | |
|---|---|---|---|
| 🔔 | Needs you | 🙋 | Claude asks you something |
| 🤖 | With Claude | ✅ ❌ | Someone approved, or asked for changes |
| ⏳ | Waiting | 👀 | Someone reviewed |
| 🎉 | Done today | 🔧 | Someone fixed or pushed |
| 🧊 | Stuck, in the week | 💬 | Someone commented |
| | | 🚀 | Merged |

The table in the details has three quiet signs instead, because four emojis below each other are a wall: `✓` in order, `✗` not in order, `○` not decided.

In a terminal, only emojis that are always two columns wide are used. Others, such as ⚠️ or ⚔️, shift the text in some terminals.

## Sizes

The layout follows the terminal's size and changes while you resize it, or when you pick up your phone.

| Columns | Layout |
|---|---|
| 110 or more | List and details side by side |
| 70 to 109 | List on top, details below |
| 38 to 69 | One column. Opening a PR shows it full screen, with a way back |
| Under 38, or under 16 rows | A short message asking for more room |

When space runs out, things go in this order: the progress bar (the numbers stay), the author's name, the repo's name (the number stays), and the end of the title. What it's waiting for is never cut: it wraps.

## On a phone

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="images/phone-dark.svg">
  <img src="images/phone-light.svg" width="620" alt="The dashboard on a phone: the list with large rows, and one pull request with large buttons">
</picture>

- **A card is at least three lines tall plus a gap**, and all of it is one target. That's roughly the size of a fingertip. What's done today has two lines, and the gap below counts as well.
- **Buttons are three lines tall** and fill the width. No key letters, because there's no keyboard.
- **"Go ahead" sits above the rest**, away from "Stop".
- **Nothing needs a long press, a drag, a hover or a modifier key.** Scrolling works by swipe, and also by tapping `▲ more` and `▼ more` at the edges.
- **Links open on the device you're holding.** They're real terminal links, so the phone opens them in its own browser.
- **Writing is optional.** "Not yet" offers ready-made reasons (*wait for me*, *after the release*, *I want to look first*), with typing as the last choice.

## When Claude asks

Claude calls you in only when a person is really needed, so this has to be quick to understand and quick to answer.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="images/question-dark.svg">
  <img src="images/question-light.svg" width="330" alt="A question by Claude, with why it asks and the possible answers as buttons">
</picture>

- The list shows the question itself. The PR stays under 🔔 **Needs you** until it's settled.
- The question stands on its own: what's open, and why Claude can't settle it. It's never cut off.
- Up to four options, one key or tap each, with the recommended one first. `r` opens a line for your own words, and `l` leaves it to Claude.
- Next to the list, the number keys belong to the teams. `Enter` opens the question on its own, and there they choose an answer.
- Below it says what Claude does meanwhile, so you know whether there's a hurry.
- Claude asking for a permission or a login looks different: it says so, and the only button is "Claude", because that has to happen in its tab.

## Going ahead

The most serious button in the app, so it always asks once, and `Enter` never triggers it.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="images/go-ahead-dark.svg">
  <img src="images/go-ahead-light.svg" width="590" alt="The last question before a merge: what is merged where, who approved it, and what the merge does">
</picture>

It shows the exact commit, who approved, and whatever Claude noted from the PR, such as what a merge deploys. For an approval it shows the review text that will be posted in your name.

Afterwards the PR moves to **🎉 Done today** with its time. That's the whole celebration, plus one short sound.

## No accidents

The list changes while you use it, and some buttons can't be undone. So:

- **Only you move the selection**, once the first fresh list is there. When the selected PR is gone or merged, its neighbour among the open ones takes over, so the list never scrolls away from what needs you. Keys act on what you see, never on something in another team or outside of a search.
- **A dialog never closes by itself.** If there's nothing left to decide, it says so and stays until you close it. Otherwise the rest of a sentence that you're typing would turn into keys, and `g` `y` is a go-ahead.
- **A tap is for what was there when you aimed.** If the screen changed by itself within the last half second, the tap counts for the picture before. The second tap of a double tap never does something else than the first.
- **The facts in a go-ahead are about the same commit.** If the list still knows an older one, the dialog says that its approvals and checks aren't read yet.
- **What you asked for gets finished**, even if you quit right after. The dashboard closes a moment later then.
- **Confirming that Claude no longer asks is the last thing `Esc` does.** First it closes everything else, and the key is only shown when it confirms.
- **A key that can't do anything says why.**

## The week

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="images/week-dark.svg">
  <img src="images/week-light.svg" width="740" alt="The numbers of week 51 in four parts: your pull requests, your reviews, Claude's share, and what's stuck. Each number has bars for eight weeks and a word such as faster or slower.">
</picture>

Trends use words next to the bars, because "↑ 12%" doesn't say whether that's good. Only what got better is green. What got worse is said, not shouted.

- `←` and `→` go to other weeks, and so do the numbers in the corner. `Esc` goes back to the list.
- The numbers known from last time are there at once. What's new is read behind them. The very first time there's nothing to show yet, so the screen says what it's doing and that it takes about 20 seconds.
- `r` writes the report and `o` opens it. Until there is one, `Enter` writes it, and afterwards it opens it. You can go on working while Claude writes.
- The screen says where the file is and how many places you should check.
- On Friday afternoon a line above the list says that it's time. Once you've looked at the week, or the report exists, it's gone.
- On a phone each number takes two lines, and the two buttons at the bottom are as wide as the screen.

## Colour

Riposte keeps your terminal's own background and picks the light or dark set to match it. Only the selected row has another one: yours, with 8% of the text colour mixed in. Where the terminal doesn't tell its background, the mark at the edge and bold letters are enough.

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
| Lines | `#4A515C` | `#B4BAC4` | Lines and borders, never text |

- Each one that's used for text has a contrast of at least 5:1 on black, white and six common theme backgrounds, and a test checks it. On the selected row it's at least 4.5:1, which is the minimum for readable text.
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
| `↑` `↓` or `k` `j` | Move | `g` | Go ahead: merge, approve, or both |
| `Enter` | The main button, never "go ahead" | `n` | Not yet, send it back |
| `a` / `A` | Attack: hold / auto | `t` | Go to Claude's tab |
| `d` / `D` | Defend: hold / auto | `o` | Open in the browser |
| `f` / `F` | Flèche, for a package update: hold / auto | | |
| `←` `→` or `Tab` | The previous or next team | `x` | Stop the session (asks first) |
| `1`–`9`, `0` | One team, all teams | `r` | Refresh |
| `/` | Find | `?` | All keys |
| `m` | All that's done today | `q` | Quit |
| `w` | The week, and back | `Page Up` `Page Down` | Scroll the details |
| `←` `→` | In the week: another one | `r` `o` | In the week: write the report, open it |
| `Esc` | Back | | |

Everything with a key also has something to click. [Every key can be changed](configuration.md#keys-your-own-keys).

## States

| State | What you see |
|---|---|
| **Starting** | The last known list at once, marked "from 08:12", while fresh data loads |
| **Nothing to do** | "✨ Nobody's waiting for you." The other groups stay visible below. |
| **No PRs at all** | "No open pull requests." |
| **GitHub unreachable** | The last known list stays. The header says "offline since 14:02" in yellow. |
| **Signed out of GitHub** | What's wrong and the command that fixes it, on top of the list: `gh auth login` |
| **A repo without a folder** | The PR is listed as usual. Attack, defend and flèche explain which setting is missing. |
| **Claude stopped by itself** | "Claude stopped". It counts as needing you, and Enter takes you there. |
| **Claude stops asking you** | After a change to the configuration: for which teams or repos Claude now merges and approves by itself, in yellow on top of every screen. It stays until you confirm it with `Esc` or a tap. |
| **Something else went wrong** | What happened, in the footer, for a few seconds |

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

Names are people's own names. "Attack", "defend" and "flèche" are the names of the skills and appear only as buttons and keys. They never leave your machine, so a teammate never reads that they were attacked.

## Accessibility

- Works fully by keyboard, fully by mouse, and fully by tap.
- `emoji = false` removes the emojis and keeps the words.
- `riposte list` prints the same list as plain sentences, for screen readers and scripts.
- Sounds and notifications always repeat something that's also on the screen.

## Before we call it done

Each screen is checked at 120, 80 and 42 columns, in dark and light, without colour, in Rex on a Mac and a phone, and in at least two other terminals.
