# Spec Delta

## ADDED Requirements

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
