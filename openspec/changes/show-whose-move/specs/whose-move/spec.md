# Spec Delta

## Purpose

Decide which pull requests matter to you, whose move each one is, and what it's waiting for.

## ADDED Requirements

### Requirement: Which pull requests
The system SHALL show your open pull requests, those that request your review, and those you reviewed that are still open. A request to a group you belong to SHALL count only when nobody from it has reviewed yet. Other pull requests SHALL NOT be shown.

#### Scenario: Not involved
- **WHEN** Jonas opens a pull request and asks Aiko for a review
- **THEN** you don't see it

#### Scenario: Reviewed earlier
- **WHEN** you approved a pull request and it's still open
- **THEN** it's shown under their move

### Requirement: Exactly one group
Every pull request SHALL be in exactly one group: your move, Claude's move or their move. When several reasons apply, the first of these SHALL count: Claude asks or holds; Claude works or watches; something waits for you; something waits for others.

#### Scenario: Claude is on it
- **WHEN** your pull request has unanswered comments and Claude is fixing them
- **THEN** it's Claude's move

#### Scenario: Claude asks
- **WHEN** Claude is fixing comments and asks a question
- **THEN** it's your move

### Requirement: Your move on your own pull request
Without a session, your own pull request SHALL be your move when it has unanswered review points, requested changes, a failed required check, a conflict, or is ready to merge or only behind its base.

#### Scenario: Comments
- **WHEN** Mina left three comments and nobody has answered
- **THEN** it's your move and says that there are 3 points to answer

#### Scenario: Waiting for a review
- **WHEN** your pull request has no review and its checks are green
- **THEN** it's their move and names the person it waits for

### Requirement: Your move as a reviewer
Without a session, a teammate's pull request SHALL be your move when your review is requested, or when the author pushed or replied after your last review that wasn't an approval.

#### Scenario: Fixes to check
- **WHEN** you requested changes and Jonas pushed after that
- **THEN** it's your move and says what there is to check

#### Scenario: Nothing new
- **WHEN** you requested changes and Jonas hasn't done anything since
- **THEN** it's their move

### Requirement: One sentence and an age
Each pull request SHALL have one sentence that says what it waits for, with the person's name where there is one, and how long it has been waiting for that.

#### Scenario: Age of the wait
- **WHEN** a pull request is five days old and your review was requested an hour ago
- **THEN** the age says one hour

### Requirement: Order
Your move SHALL come first, then Claude's, then theirs. Within a group, the longest wait SHALL be on top. Holds SHALL come before everything else, and drafts last.

#### Scenario: Two waits
- **WHEN** two pull requests wait for you, one for three hours and one for ten minutes
- **THEN** the one with three hours is above the other
