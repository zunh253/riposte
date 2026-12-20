# package-updates Specification

## Purpose

Take a package update that a bot opened from a quick review to its merge, and leave the bot to fix what the bot can fix, so that Claude's approval stays worth something.

## Requirements

### Requirement: What's an update
A pull request SHALL count as an update when the Renovate or the Dependabot app opened it, or an account that the configuration lists as an update bot. Pull requests by other bots and by people SHALL NOT count.

#### Scenario: Renovate
- **WHEN** Renovate opens a pull request in acme/web-app that asks for your review
- **THEN** it's an update

#### Scenario: Another bot
- **WHEN** an app that prepares releases opens a pull request
- **THEN** it isn't an update, and only attack is offered for it

#### Scenario: A bot that's a normal account
- **WHEN** Renovate runs as the account acme-renovate, and the configuration lists it
- **THEN** its pull requests are updates

### Requirement: Through to the merge
`/fleche` SHALL review an update, approve it and merge it, and stay on it until it's merged or closed, or until you stop it. When the update changes after the approval, it SHALL look again before the merge.

#### Scenario: A patch update
- **WHEN** you start Flèche without hold on an update whose required checks are green and that needs nothing else
- **THEN** Claude approves it, merges it, and reports

#### Scenario: The bot pushes after the approval
- **WHEN** the bot pushes a new commit after Claude approved
- **THEN** Claude looks at what's new and approves again before it merges

#### Scenario: A newer version replaces it
- **WHEN** the bot closes the update because a newer one replaces it
- **THEN** the session ends, and the report says that the bot closed it

### Requirement: A quick review
`/fleche` SHALL check which packages change and from which version to which, what their release notes say about breaking changes, whether the repository uses what changed, and the required checks. It SHALL NOT approve while a required check fails because of the update.

#### Scenario: A breaking change that doesn't matter here
- **WHEN** a major update removes a function that the repository doesn't use
- **THEN** Claude approves, and the approval says why the breaking change doesn't matter here

#### Scenario: A test fails
- **WHEN** a required test fails since the update
- **THEN** Claude doesn't approve

### Requirement: The bot rebases first
When an update conflicts with its base, or is behind and the repository's rules want it up to date, `/fleche` SHALL ask the bot to rebase it and wait. It SHALL bring the branch up to date itself only when the bot can't be asked, or hasn't done it within one hour.

#### Scenario: Two updates collide
- **WHEN** Claude merged one update, and another one in the same repository now conflicts in the lockfile
- **THEN** Claude asks the bot to rebase the second one, waits, looks at the new commit, approves and merges, without a commit of its own

#### Scenario: The bot doesn't react
- **WHEN** an hour after Claude asked, the update still conflicts
- **THEN** Claude resolves the conflict itself, and treats it as a fix of its own

### Requirement: A fix of its own needs a person
When an update can't be merged without a change by Claude, `/fleche` SHALL make the change, push it, and then neither approve nor merge. It SHALL call you in with at least two options: someone else reviews it, or you merge it anyway.

#### Scenario: A renamed function
- **WHEN** an update renames a function that the repository calls
- **THEN** Claude changes the calls, pushes, and the update needs you with that question

#### Scenario: Someone else reviews
- **WHEN** you answer that someone else reviews it
- **THEN** Claude waits for another person's approval, and then merges

#### Scenario: Merge anyway
- **WHEN** you answer that you merge it anyway
- **THEN** Claude approves and merges it, in hold mode only after your go-ahead

### Requirement: Merging within the rules
`/fleche` SHALL merge only the commit it checked, and only as the repository's rules allow. It SHALL NOT skip a rule, and SHALL NOT leave the merge to GitHub for later.

#### Scenario: A code owner is needed
- **WHEN** the rules want an approval by a code owner, and you aren't one
- **THEN** nothing is merged, and Claude says who has to approve
