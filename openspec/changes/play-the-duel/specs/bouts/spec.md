# Spec Delta

## Purpose

Show the progress of a pull request as a fencing bout between you and the pull request, rewarding good outcomes only.

## ADDED Requirements

### Requirement: Touches when defending
On your own pull request, you SHALL score one touch for each review thread by someone else that you or Claude answered and that was then resolved. The pull request SHALL score one for each thread that's reopened after that, and one each time a push of yours turns a required check from green to red.

#### Scenario: Three points answered
- **WHEN** Mina raises three points and all are answered and resolved
- **THEN** the score is 3 : 0

#### Scenario: Reopened
- **WHEN** Mina then reopens one of them, and it's answered and resolved again
- **THEN** the score is 4 : 1

### Requirement: Touches when attacking
On a teammate's pull request, you SHALL score one touch for each must-fix you raised that's resolved after a later commit. The pull request SHALL score one for each must-fix of yours that's still open when it's merged.

#### Scenario: Fixed
- **WHEN** you raise a must-fix, Jonas pushes a commit, and the thread is resolved
- **THEN** you score one touch

#### Scenario: Resolved without a change
- **WHEN** a must-fix is resolved and there was no commit since you raised it
- **THEN** nobody scores

### Requirement: What never scores
Nits, questions, the number of comments and threads between other people SHALL NOT score. The score SHALL always be between you and the pull request, and never name a person as the opponent.

#### Scenario: Ten nits
- **WHEN** you leave ten nits and all are fixed
- **THEN** the score doesn't change

### Requirement: Rounds and ripostes
A round SHALL be a review with at least one point and everything answering it until the next review. When every point of a round is answered within one working hour after the review, the system SHALL mark it as a riposte.

#### Scenario: Riposte
- **WHEN** Mina raises three points at 10:00 and all are answered by 10:26
- **THEN** that round is marked as a riposte

#### Scenario: One point left
- **WHEN** two of three points are answered within the hour and the third the next day
- **THEN** it isn't a riposte

### Requirement: The result
When a pull request is merged, or approved by you in an attack, the system SHALL show once a result card with the score, rounds, ripostes and duration. Without a touch against you, it SHALL be called a clean bout. A pull request closed without a merge SHALL be shown as called off, without a score.

#### Scenario: Merged overnight
- **WHEN** a pull request is merged while the dashboard is closed
- **THEN** its result card appears the next time you open it

#### Scenario: Several at once
- **WHEN** three bouts ended since you last looked
- **THEN** their results are shown together on one card

### Requirement: Optional
The game and its motion SHALL each have a switch. With the game off, no score, streak or result card SHALL appear, and everything else SHALL work the same.

#### Scenario: Game off
- **WHEN** you switch the game off and a pull request is merged
- **THEN** a plain line says that it was merged
