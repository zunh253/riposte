# pull-request-state Specification

## Purpose

Say what one pull request needs right now, seen as its author or as a reviewer, and what's new since the last look.

## Requirements

### Requirement: Finding the pull request
The system SHALL accept a GitHub pull request link, the form `owner/repo#number`, or nothing. With nothing, it SHALL use the pull request of the current branch, and prefer an open one when there are several. It SHALL work when the remote uses an SSH host alias.

#### Scenario: Current branch
- **WHEN** the command runs without a reference on a branch that has an open pull request
- **THEN** that pull request is used

#### Scenario: Linear link
- **WHEN** the reference is a Linear link
- **THEN** the command fails and says to pass the GitHub link instead

#### Scenario: Nothing found
- **WHEN** the branch has no pull request
- **THEN** the command fails and names the branch and the repository

### Requirement: What blocks the merge
The system SHALL list everything that keeps an open pull request from being merged: being a draft, conflicts, requested changes with the person's name, missing approval, unresolved threads, required checks that failed or still run, and being behind the base branch. If GitHub blocks the merge for another reason, it SHALL say so.

#### Scenario: Several blockers
- **WHEN** a pull request has an open change request from Mina and two unresolved threads
- **THEN** both are listed, with Mina's name and the number two

#### Scenario: Optional check failed
- **WHEN** only an optional check has failed and everything else is in order
- **THEN** the pull request is reported as ready, and the failed check is still shown

#### Scenario: Approval by a bot
- **WHEN** the only approval comes from a bot
- **THEN** the pull request still counts as not approved

#### Scenario: Another approval needed
- **WHEN** it has an approval but the rules want one more
- **THEN** it says that a code owner or someone other than the last pusher has to approve

### Requirement: News for the author
For the author, the system SHALL treat as news: comments and reviews by others, open threads, failed checks, checks still running 90 minutes after the push, conflicts, someone else's push, being approved but behind, and being ready. Top-level comments by bots SHALL NOT be news.

#### Scenario: Someone else pushed
- **WHEN** Jonas pushes to your branch
- **THEN** the news says that Jonas pushed and that you should pull before editing

#### Scenario: Coverage comment
- **WHEN** a bot adds a top-level comment
- **THEN** it isn't news

#### Scenario: Approved and still blocked
- **WHEN** it's approved and green, GitHub still blocks it, and 15 minutes have passed since the push
- **THEN** that is news

### Requirement: News for a reviewer
For a reviewer, the system SHALL treat as news: new commits, the author's comments and reviews, replies in the reviewer's own threads, the reviewer's threads being resolved by someone else, the reviewer's approval being dismissed, and a request for their review. Conversations between others SHALL NOT be news.

#### Scenario: Author resolves a thread
- **WHEN** the author resolves a thread that you opened
- **THEN** the news names the person and the file

#### Scenario: Approval reset
- **WHEN** your approval is dismissed
- **THEN** the news says that your review no longer counts

#### Scenario: Others talking
- **WHEN** Mina comments in a thread that you didn't open, on a pull request by Jonas
- **THEN** it isn't news for you

### Requirement: Remembering what was seen
The system SHALL remember per pull request and role what it has already reported, and report only what's new. The first look, and a look that asks for everything, SHALL show all that is still open. A pull request that was merged or closed SHALL be reported with who did it.

#### Scenario: Second look
- **WHEN** `state` runs twice and nothing happened in between
- **THEN** the second run says that nothing is new

#### Scenario: First look
- **WHEN** a pull request is looked at for the first time
- **THEN** every unresolved thread and unanswered review is shown, and resolved ones aren't listed as new

### Requirement: Progress and rounds
The system SHALL count how many review points are resolved, out of all that were raised by anyone other than the author. A round SHALL start with the first point raised after the author last reacted with a commit, a reply or a comment.

#### Scenario: Halfway
- **WHEN** Mina raised four points and two of them are resolved
- **THEN** the progress is two of four, in round one

#### Scenario: Two reviewers at once
- **WHEN** Mina and Aiko both raise points before the author reacts
- **THEN** it's still round one

#### Scenario: No review yet
- **WHEN** nobody has raised a point
- **THEN** there's no progress to show, and that differs from everything being resolved

### Requirement: News for whoever lands an update
For the one who reviews and merges an update, the system SHALL treat as news what's news for a reviewer, and also comments and reviews by anyone else, the bot's own comments, failed checks, checks still running 90 minutes after the push, conflicts, being behind when the rules want it up to date, and being ready apart from the approval.

#### Scenario: Another update was merged
- **WHEN** another update in the same repository was merged, and this one now conflicts
- **THEN** that's news

#### Scenario: Someone else approved
- **WHEN** Mina approves an update after Claude pushed a fix to it
- **THEN** that's news, with her name

#### Scenario: Ready
- **WHEN** the last required check passes and only the approval is missing
- **THEN** that's news

#### Scenario: The bot can't update the lockfile
- **WHEN** Renovate comments that it couldn't update the lockfile
- **THEN** that's news, although top-level comments by bots aren't news otherwise
