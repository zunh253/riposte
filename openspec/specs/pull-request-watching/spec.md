# pull-request-watching Specification

## Purpose

Let a Claude session wait for hours at no cost, and wake it only when there's something to act on.

## Requirements

### Requirement: Waking for news
`watch` SHALL wait until there's news for the given role, print it in the same form as `state`, mark it as seen, and end. It SHALL end at once when the pull request is already merged or closed.

#### Scenario: News arrives
- **WHEN** Mina submits a review while `watch` is waiting for the author
- **THEN** `watch` prints the review and ends

#### Scenario: Already merged
- **WHEN** `watch` starts on a merged pull request
- **THEN** it says who merged it and ends at once

#### Scenario: Two sessions
- **WHEN** another session looks at the same pull request while `watch` is waiting
- **THEN** `watch` still reports everything that's new to its own session

### Requirement: Letting a burst settle
When the news is conversation or new commits, the system SHALL wait until nothing more has arrived for 60 seconds for an author and 150 seconds for a reviewer or whoever lands an update. Other news, such as a failed check, SHALL be reported at once.

#### Scenario: Eight comments in a row
- **WHEN** a reviewer posts eight comments within two minutes
- **THEN** the author's `watch` wakes once, with all eight

#### Scenario: Required check fails
- **WHEN** the only news is a failed check
- **THEN** `watch` ends without waiting

#### Scenario: A conflict in an update
- **WHEN** an update starts to conflict while `watch` waits for whoever lands it
- **THEN** `watch` ends without waiting

### Requirement: Noticing everything
The system SHALL react to GitHub's events when they're available, and SHALL look at the full state at least every five minutes, because events don't cover every change. Without events, it SHALL look every 90 seconds.

#### Scenario: Resolved thread
- **WHEN** a thread is resolved, which causes no event
- **THEN** a reviewer's `watch` reports it within five minutes plus settling time

#### Scenario: Events unavailable
- **WHEN** listening for events fails three times in a row
- **THEN** `watch` continues by looking every 90 seconds

### Requirement: Checks for a reviewer
`watch` SHALL wake a reviewer for finished checks only when asked to.

#### Scenario: Waiting for green
- **WHEN** a reviewer waits with the checks option and the last running check finishes
- **THEN** `watch` ends and says whether the checks are green

### Requirement: Ending a long wait
After 12 hours without news, or another given time, `watch` SHALL end with a line that starts with `QUIET` and says what the pull request still waits for. After 30 minutes without an answer from GitHub, it SHALL fail with a line that starts with `WATCH FAILED`.

#### Scenario: Quiet night
- **WHEN** nothing happens for 12 hours
- **THEN** `watch` ends with `QUIET` and the remaining blockers

#### Scenario: Short outage
- **WHEN** GitHub doesn't answer for ten minutes and then does
- **THEN** `watch` continues as if nothing happened

### Requirement: Stopping
`done` SHALL forget what was seen for the pull request and remove the event subscription that Riposte created. It SHALL leave subscriptions made by others alone.

#### Scenario: Someone else's subscription
- **WHEN** another tool has its own subscription to the same pull request
- **THEN** `done` leaves it in place
