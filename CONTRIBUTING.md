# Contributing

## Set up

You need [mise](https://mise.jdx.dev). It brings everything else, in the right version.

```sh
mise trust
mise install
mise run setup   # Git hooks
mise run check   # everything CI checks
```

Without mise: install Go and the tools listed in [`mise.toml`](mise.toml), and run the commands from its tasks by hand.

## Everyday commands

| Command | Does |
|---|---|
| `mise run check` | Everything CI checks |
| `mise run dev` | The dashboard with made-up pull requests |
| `mise run test` | Only the tests |
| `mise run pictures` | Draws the screens for the tests and the docs again, after you changed how something looks |
| `mise run fmt` | Formats the code and fixes what can be fixed |
| `mise run audit` | Known vulnerabilities, secrets, unsafe workflows |
| `mise run outdated` | Shows updates for modules and tools |
| `mise run update` | Installs them and checks that everything still works |
| `mise run release-try` | Builds what a release would contain into `dist/` |

## From idea to release

1. **An issue** says what's missing and for whom.
2. **An OpenSpec change** in `openspec/changes/` says exactly how it should behave. Start one with `/openspec-propose`. Small fixes that don't change behaviour don't need one.
3. **A pull request** has the code and its tests. Big changes take several, and the last one archives the change.
4. **A milestone** is a release. `mise run release 0.4.0` makes one from `main`, with the titles of the pull requests as its notes.

## Rules that matter

- **Rules stay pure.** Anything that decides something is a function without side effects. The linter guards the [package boundaries](docs/architecture.md#packages).
- **Test behaviour,** not implementation. A fixed bug gets a test that fails without the fix.
- **A new dependency** needs a reason in the pull request and a line in the tech spec.
- **No work details.** This repository never mentions an employer, colleagues, private repositories or their issue keys. Use `acme/web-app`, `WEB-12` and Mina. To have a hook check it, put your own words into `.git/info/private-words`, one per line.
- **Commits are signed** and say what changes for the user.
