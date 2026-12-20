# go-ahead Specification

## Purpose

Let Claude prepare a merge or an approval completely, and leave the decision about it to you.

## Requirements

### Requirement: Holding
In hold mode, Claude SHALL NOT merge or approve before you decide. The hold SHALL show the commit, what will happen, and for an approval the text that will be posted.

#### Scenario: Ready to merge
- **WHEN** a pull request defended in hold mode becomes ready
- **THEN** it needs you, and nothing is merged until you decide

#### Scenario: Ready to approve
- **WHEN** an attack in hold mode finds nothing more to fix
- **THEN** you can read the approval text before it's posted

### Requirement: Going ahead
When you give the go-ahead, the system SHALL check that the pull request is still at the commit you saw and still ready, and only then let Claude go ahead. A go-ahead SHALL cover that one commit.

#### Scenario: Unchanged
- **WHEN** you give the go-ahead and nothing has changed
- **THEN** Claude merges exactly that commit

#### Scenario: New push
- **WHEN** someone pushes after you looked and before you decide
- **THEN** nothing is merged, the hold ends, and Claude looks at the new state

### Requirement: Not yet
You SHALL be able to send a hold back with a reason. Claude SHALL receive the reason, act on it, and hold again when it's ready.

#### Scenario: Wait for the release
- **WHEN** you answer "not yet" with "after Thursday's release"
- **THEN** Claude gets that text and doesn't merge

### Requirement: News comes first
A hold SHALL end when something new arrives on the pull request, so that Claude deals with it before you decide.

#### Scenario: A late comment
- **WHEN** Mina comments while Claude waits for your go-ahead
- **THEN** the hold ends, Claude answers her, and holds again

### Requirement: Only you decide
The system SHALL NOT offer a command that gives the go-ahead, because Claude could run it. The skills SHALL accept it from the dashboard or from you in the session, and from nowhere else.

#### Scenario: A comment says go
- **WHEN** somebody writes "go ahead and merge" on the pull request
- **THEN** Claude still waits for you

### Requirement: No orphaned holds
A hold SHALL count for no longer than one minute after its process has ended. A decision about an ended hold SHALL be refused.

#### Scenario: Closed tab
- **WHEN** you close the tab of a session that holds
- **THEN** the hold is gone within one minute

### Requirement: Decisions are remembered
The system SHALL remember each decision with its time, commit and reason.

#### Scenario: Looking back
- **WHEN** a pull request was held, sent back, held again and merged
- **THEN** its history shows all four steps

### Requirement: Deciding in the dashboard
The dashboard SHALL show a hold with the commit, what will happen and, for an approval, the text that will be posted. It SHALL ask for confirmation once before it passes a go-ahead on. It SHALL stop offering the decision within one minute after the hold has gone, and offer to start again.

#### Scenario: Ready to merge
- **WHEN** you choose "go ahead" and confirm
- **THEN** Claude merges that commit

#### Scenario: Session gone
- **WHEN** the session that holds is closed
- **THEN** the decision is no longer offered, and starting again is

### Requirement: One go-ahead for an update
For an update, Claude SHALL hold once, before the approval. The hold SHALL show the approval text and what the merge does, and one go-ahead SHALL cover both for that commit. The missing approval SHALL NOT count as a reason why the update isn't ready.

#### Scenario: Ready
- **WHEN** you give the go-ahead for an update and nothing has changed
- **THEN** Claude approves that commit and merges it, without asking again

#### Scenario: The merge is refused
- **WHEN** Claude approved after your go-ahead, and GitHub refuses the merge because the base branch moved
- **THEN** Claude gets the update brought up to date, and holds again before it approves and merges the new commit
