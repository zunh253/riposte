# Configuration

Everything that differs between people is in one file: `~/.config/riposte/config.toml`. It's plain [TOML](https://toml.io), and it's yours to edit.

If you've set `XDG_CONFIG_HOME`, it's in the `riposte` folder in there instead.

## Make it, change it, check it

| You want to | Do this |
|---|---|
| Create the file | `riposte setup`. It looks at your PRs from the last 90 days and at the folders on your computer, shows you the whole file, and saves it after a yes. |
| Add new repos or teams later | `riposte setup` again. It only adds to the end. Everything that's there stays, comments included. |
| Change something | Open the file in your editor and save it. A running dashboard picks that up within a second or so. |
| Check it | `riposte config check`. It also finds folders that are missing, or that are a clone of another repo. |
| Let Claude do it | Tell it what you want, such as "add this repo to riposte" or "I'm off next week, tell riposte". It needs the [`/riposte` skill](#let-claude-do-it). |
| Start over | Move the file away, then `riposte setup`. |

You can keep the file with your other dotfiles and link to it. `riposte setup` follows the link.

### Let Claude do it

`riposte skills install` adds the `/riposte` skill to Claude Code. With it, Claude knows where the file is, reads this page for your version, changes as little as possible, and checks the result. You don't have to type `/riposte`: it's enough to mention Riposte.

Claude only sets `finish = "auto"` when you ask for exactly that, and asks before it adds a repo to a team that has it. If either ever happens, an open dashboard says so on top of every screen until you press `Esc` or tap on it. `riposte config check` lists the teams it's set for.

`riposte config docs` shows this page in the terminal.

## The smallest file

```toml
owners = ["acme"]
```

That's enough to see your PRs. Teams give you the tabs on top, and repos let Claude start working.

## A complete file

```toml
owners = ["acme"]          # whose repos to look at
update_bots = ["acme-renovate"]  # opens package updates too

[me]
work_days = ["mon", "tue", "wed", "thu", "fri"]
work_hours = "09:00-17:00"
respond_within = "8h"      # in working hours, later it's overdue
days_off = ["2026-12-24", "2026-12-25"]

[[team]]
key = "WEB"                # the issue key in PR titles
repos = ["acme/web-app"]   # for PRs without a key
finish = "hold"            # ask before a merge or an approval

[[team]]
key = "API"
repos = ["acme/api"]
finish = "auto"            # let Claude finish by itself

[[repo]]
name = "acme/web-app"
folder = "~/code/web-app"

[[repo]]
name = "acme/api"
folder = "~/code/api"
rex_session = "backend"    # left out: the repo's name

[alerts]
notify = true
sound = true
phone = false
quiet = "18:00-08:30"

[look]
emoji = true
motion = true

[keys]
browser = "b"
```

## Every setting

Only `owners` is needed. Everything else has a default.

### Whose PRs

| Setting | Default | What it does |
|---|---|---|
| `owners` | none | The organizations and people whose repos count. PRs anywhere else aren't shown. |

### Package updates

Renovate and Dependabot open package updates, and Flèche reviews, approves and merges them for you. Their GitHub apps are known already. If another account opens them, such as a Renovate that your company runs itself under a normal account, add it here.

| Setting | Default | What it does |
|---|---|---|
| `update_bots` | none | More logins whose PRs are package updates, such as `["acme-renovate"]`. Renovate and Dependabot always count. |

### `[me]`: your working time

It decides when something is overdue, and how the [numbers of your week](product.md#the-week) are counted.

| Setting | Default | What it does |
|---|---|---|
| `work_days` | Monday to Friday | `mon`, `tue`, `wed`, `thu`, `fri`, `sat`, `sun` |
| `work_hours` | `"09:00-17:00"` | From and to, always with two digits. It can't go past midnight. The reminder for the weekly report comes three hours before the end of your last working day. |
| `respond_within` | `"8h"` | How much of your working time something may wait for you. After that it's overdue. Such as `"8h"`, `"90m"` or `"1h30m"`. |
| `days_off` | none | Holidays and vacation, such as `"2026-12-24"`. One entry for each day. |

### `[[team]]`: the tabs on top

One block for each team. They appear in the order of the file, and `1` to `9` follow the same order. With a single team there are no tabs, because there's nothing to switch between.

| Setting | Default | What it does |
|---|---|---|
| `key` | needed | The team's issue key. With `WEB`, a PR called "WEB-311 Mark months" belongs to it. |
| `repos` | none | Repos whose PRs belong to the team when the title has no known key. |
| `finish` | `"hold"` | `"hold"`: Claude asks you before it merges or approves. `"auto"`: it doesn't. This is what `Enter` and `riposte start` go by. `a`, `d` and `f` always ask, and `A`, `D` and `F` never do. |

The key in the title wins over the repo. A PR that fits no team is only shown under "All".

### `[[repo]]`: where Claude works

One block for each repo in which you want to start Claude. PRs in other repos are still shown.

| Setting | Default | What it does |
|---|---|---|
| `name` | needed | Owner and repo, such as `"acme/web-app"` |
| `folder` | needed | Your clone of it. It starts with `/` or `~/`. |
| `rex_session` | the repo's name | The [Rex](https://www.superlogical.com/rex) session in which Claude's tab opens. If it doesn't exist, it's created. |

### `[alerts]`: how to get your attention

There are [three kinds of alerts](product.md#getting-your-attention), and `riposte alert` shows how one looks and sounds. In Rex, how they look and sound is up to Rex's own settings.

| Setting | Default | What it does |
|---|---|---|
| `notify` | `true` | Show notifications. In Rex, `false` switches the sound off as well. |
| `sound` | `true` | Play a short sound. In Rex it has no effect, because Rex decides about that. |
| `phone` | `false` | Let Claude send its own notifications too while the dashboard is open. They reach your phone, but you may hear about the same thing twice. |
| `quiet` | none | When to stay silent, such as `"18:00-08:30"`. It may go past midnight. Afterwards you get one alert with what still waits for you. |

### `[look]`

| Setting | Default | What it does |
|---|---|---|
| `emoji` | `true` | `false` removes the emojis and keeps the words |
| `motion` | `true` | `false` turns off the short highlight when a PR moves to another group |

### `[keys]`: your own keys

Write what it does, and the key you want:

```toml
[keys]
browser = "b"
quit = "Q"
```

| Name | Default | Name | Default |
|---|---|---|---|
| `up` | `↑` `k` | `browser` | `o` |
| `down` | `↓` `j` | `stop` | `x` |
| `previous_team` | `←` `Shift+Tab` | `find` | `/` |
| `next_team` | `→` `Tab` | `more` | `m` |
| `main` | `Enter` | `week` | `w` |
| `go_ahead` | `g` | `refresh` | `r` |
| `not_yet` | `n` | `help` | `?` |
| `start` | `a` `d` | `quit` | `q` |
| `start_auto` | `A` `D` | `claude` | `t` |
| `fleche` | `f` | `fleche_auto` | `F` |

- A key is one character, or one of `enter`, `space`, `tab`, `up`, `down`, `left` and `right`. Upper and lower case are different keys.
- Yours replaces all the default keys of that name. With `start = "s"`, `s` both attacks and defends.
- Each key does one thing. If yours is taken, give the other one a new key as well.
- Numbers belong to the teams and to Claude's questions.

## When there's a mistake

Riposte doesn't guess. It names the line, and usually what you meant:

```text
~/.config/riposte/config.toml has a mistake:
  line 3: there's no setting "me.respond_witin". Did you mean "respond_within"?
```

A dashboard that's already open keeps the last good settings and shows the mistake, so you can try things out while it runs.

| You see | That's why |
|---|---|
| No tabs on top | There are fewer than two `[[team]]` blocks |
| A PR is missing | Its owner isn't in `owners`, or it doesn't involve you |
| A PR is only under "All" | Its title has no known key, and no team lists its repo |
| "…has no folder yet" when you start Claude | The repo has no `[[repo]]` block. `riposte setup` adds it if it finds a clone. |
| Everything is overdue after a vacation | Those days aren't in `days_off` |
