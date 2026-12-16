# Riposte

A personal terminal dashboard for pull requests, in Go. It shows which ones need you and starts the `/attack` and `/defend` Claude Code skills. Everything in the specs is built.

## Where things are

| Question | Answer |
|---|---|
| What should it do, exactly? | `openspec/specs/` (built) and `openspec/changes/` (planned). These win over everything else. |
| Why, and for whom? | `docs/product.md` |
| How does it look and speak? | `docs/design.md` |
| How is it built? | `docs/architecture.md` |
| What could go wrong? | `docs/security.md` |
| What's next? | GitHub issues and milestones |

Each fact has one home. Link to it instead of repeating it.

## Working here

- Run `mise run check` before you say that something is done. `mise run audit` after touching dependencies or workflows.
- Take an issue, and implement its OpenSpec change with `/openspec-apply-change`. Big changes take several pull requests, and the last one archives the change.
- Behaviour that isn't in a spec gets a change first.
- "Prove first" tasks come before anything built on them. Write the result into the table in `docs/architecture.md`.

## Rules

- **Never write to GitHub** from Riposte's code. No mutations, no exceptions.
- **Never put outside text into a command** or on the screen without cleaning it.
- **Never write private names into this repository:** no employer, customer, colleague, private repository or issue key, not in code, tests, recorded data, commits or issues. Use `acme/web-app`, `acme/api`, `acme/design-kit`, the teams WEB, API and KIT, and the people Mina, Jonas and Aiko.
- **Merge with** `gh pr merge --squash --author-email "$(git config user.email)"`. Without it, GitHub puts the account's main address into the commit, and that may be one from work.
- Rules packages (`pull`, `board`, `week`) import only the standard library and each other, and take the time as an argument.
- Comments explain why. No comments about what changed.
- New dependencies need a reason. The list is in `docs/architecture.md`.
