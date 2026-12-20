# attention Specification

## Purpose

Decide which pull requests matter to you, which ones need you, and what each is waiting for.

## Requirements

### Requirement: Which pull requests
The system SHALL show your open pull requests, those that request your review, and those you reviewed that are still open. A request to a group you belong to SHALL count only when nobody from it has reviewed yet. Other pull requests SHALL NOT be shown.

#### Scenario: Not involved
- **WHEN** Jonas opens a pull request and asks Aiko for a review
- **THEN** you don't see it

#### Scenario: Reviewed earlier
- **WHEN** you approved a pull request and it's still open
- **THEN** it's shown as waiting for its author to merge

### Requirement: Exactly one group
Every pull request SHALL be in exactly one group: needs you, with Claude, or waiting. When several reasons apply, the first of these SHALL count: Claude asks, holds or has an open question; Claude works or watches; something waits for you; something waits for others.

#### Scenario: Claude is on it
- **WHEN** your pull request has unanswered comments and Claude is fixing them
- **THEN** it's with Claude

#### Scenario: Claude asks
- **WHEN** Claude is fixing comments and asks a question
- **THEN** it needs you

### Requirement: Needing you as the author
Without a session, your own pull request SHALL need you when it has unanswered review points, requested changes, a failed required check, a conflict, or is ready to merge or only behind its base.

#### Scenario: Comments
- **WHEN** Mina left three comments and nobody has answered
- **THEN** it needs you and says that there are 3 points to answer

#### Scenario: Waiting for a review
- **WHEN** your pull request has no review and its checks are green
- **THEN** it's waiting and names the person it waits for

### Requirement: Needing you as a reviewer
Without a session, a teammate's pull request SHALL need you when your review is requested, when your approval was reset, or when the author pushed or replied after your last review.

#### Scenario: Fixes to check
- **WHEN** you requested changes and Jonas pushed after that
- **THEN** it needs you and says what there is to check

#### Scenario: Pushed after the approval
- **WHEN** you approved and Jonas pushed a new commit afterwards
- **THEN** it needs you and says that there's something new since your approval

#### Scenario: Nothing new
- **WHEN** you requested changes and Jonas hasn't done anything since
- **THEN** it's waiting

### Requirement: One sentence and an age
Each pull request SHALL have one sentence that says what it waits for, with the person's name where there is one, and how long it has been waiting for that.

#### Scenario: Age of the wait
- **WHEN** a pull request is five days old and your review was requested an hour ago
- **THEN** the age says one hour

### Requirement: Order
What needs you SHALL come first, then what's with Claude, then what's waiting. Within a group, the longest wait SHALL be on top. Holds SHALL come before everything else, and drafts last.

#### Scenario: Two waits
- **WHEN** two pull requests wait for you, one for three hours and one for ten minutes
- **THEN** the one with three hours is above the other

### Requirement: Overdue
When something has waited for you longer than your response target, counted in working hours, the system SHALL mark it as overdue. The target SHALL be eight working hours unless configured otherwise.

#### Scenario: Forgotten review
- **WHEN** your review was requested nine working hours ago
- **THEN** the pull request is marked as overdue

#### Scenario: Over the weekend
- **WHEN** your review was requested on Friday one hour before work ends, and it's Monday morning
- **THEN** it isn't overdue

### Requirement: Done today
The system SHALL list the pull requests from your list that were merged since the start of the day, your own and those you reviewed, with the time, the number of rounds and the duration. The list SHALL be empty again the next day.

#### Scenario: Merged while closed
- **WHEN** a pull request of yours is merged while the dashboard is closed, and you open it the same day
- **THEN** it's listed as done today with the time of the merge

### Requirement: An update waits for its merge
Without a session, an approved update that's ready to merge SHALL need you and say so, because its bot won't merge it. When GitHub is set to merge it by itself, it SHALL be waiting instead.

#### Scenario: Approved and green
- **WHEN** you approved an update by Renovate, and its required checks are green
- **THEN** it needs you and says that it's ready to merge

#### Scenario: GitHub merges it
- **WHEN** an approved update has GitHub's automatic merge turned on
- **THEN** it's waiting
