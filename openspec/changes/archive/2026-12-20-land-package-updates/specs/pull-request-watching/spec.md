# Spec Delta

## MODIFIED Requirements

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
