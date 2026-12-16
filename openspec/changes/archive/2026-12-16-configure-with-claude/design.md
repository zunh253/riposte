# Design

- **The settings aren't in the skill.** They'd be a copy that goes stale, and the installed skill can be older than the program. The skill asks the program, which contains the page from the docs.
- **No command that changes a setting.** Writing TOML from a program loses comments and order. Claude edits text well, and the check afterwards catches mistakes.
- **Rules about `finish = "auto"` are an agreement, not a lock,** like hold itself. Claude can write any file that you can. So the change is made visible: in an open dashboard at once, and in the check at any time.
- **Reading is allowed in advance, editing isn't.** The skill may run the commands that only read. Whether Claude may edit the file is decided by your own permission settings.
