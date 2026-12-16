# Spec Delta

## Purpose

Let Claude prepare a merge or an approval completely, and leave the decision about it to you.

## ADDED Requirements

### Requirement: Holding
In hold mode, Claude SHALL NOT merge or approve before you decide. The hold SHALL show the commit, what will happen, and for an approval the text that will be posted.

#### Scenario: Ready to merge
- **WHEN** a pull request defended in hold mode becomes ready
- **THEN** it's your move, and nothing is merged until you decide

#### Scenario: Ready to approve
- **WHEN** an attack in hold mode finds nothing more to fix
- **THEN** you can read the approval text before it's posted

### Requirement: Going ahead
When you make the final touch, the system SHALL check that the pull request is still at the commit you saw and still ready, and only then let Claude go ahead. It SHALL ask for confirmation once.

#### Scenario: Unchanged
- **WHEN** you confirm and nothing has changed
- **THEN** Claude merges exactly that commit

#### Scenario: New push
- **WHEN** someone pushes after you looked and before you confirm
- **THEN** nothing is merged, the hold ends, and Claude looks at the new state

### Requirement: Not yet
You SHALL be able to send a hold back with a reason. Claude SHALL receive the reason, act on it, and hold again when it's ready.

#### Scenario: Wait for the release
- **WHEN** you answer "not yet" with "after Thursday's release"
- **THEN** Claude gets that text and doesn't merge

### Requirement: No orphaned holds
A hold SHALL disappear within one minute after its session has ended, and the pull request SHALL then offer to start again.

#### Scenario: Closed tab
- **WHEN** you close the tab of a session that holds
- **THEN** the dashboard stops offering the final touch within one minute

### Requirement: Decisions are remembered
The system SHALL remember each decision with its time, commit and reason.

#### Scenario: Looking back
- **WHEN** a pull request was held, sent back, held again and merged
- **THEN** its history in the dashboard shows all four steps
