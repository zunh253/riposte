# Design

## Context

Both skills exist and work. They need new commands, generic examples and a hold mode, which `wait-for-your-go-ahead` adds.

## Goals / Non-Goals

**Goals:** one source for skills and commands, and a safe switch away from the script.

**Non-Goals:** changing how the skills review or fix. Skills for other agents.

## Decisions

**Copy, don't link.** The installed skill is a real copy with the program's version in it. A link would break when the program moves, and a session that's already running would change under its feet.

**A fingerprint protects your edits.** The installed file carries the version and a fingerprint of what was written, in one line of its header. If the text no longer fits the fingerprint, somebody has edited it, and the installer shows the difference and asks. It also tells an outdated skill from one that only has another version number.

**Switch only after a side-by-side run.** Both versions look at the same real pull requests, as author and as reviewer, and the answers are compared. The comparison stays on the computer, because it contains real names.

**The end is the merge, for both skills.** An approval can be reset by a push, a rule or a person, and then the pull request needs the reviewer again. A skill that stopped at its approval would never notice. The reviewer's skill still doesn't merge: the branch and the moment belong to the author.

## Risks / Trade-offs

- [A session started before the switch calls a script that's gone] → The installer replaces `SKILL.md` and nothing else. A session between two waits can't be seen, so asking which ones are running wouldn't be safe. Leaving the script is.
- [A permission rule for the old script no longer matches] → The skills carry the rule for the new commands.
