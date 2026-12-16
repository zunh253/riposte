# Spec Delta

## Purpose

Show how many working days in a row nobody had to wait too long for you.

## ADDED Requirements

### Requirement: A good day
A working day SHALL count as good when, on that day, nothing that was your move had waited longer than your response target. The target SHALL be eight working hours unless configured otherwise.

#### Scenario: Answered in time
- **WHEN** every request was answered within eight working hours
- **THEN** the day adds one to the streak

#### Scenario: Forgotten review
- **WHEN** a review request passed eight working hours without a reaction from you
- **THEN** the streak starts again from zero

### Requirement: Days that don't count
Weekends, days off and working days on which nothing was your move SHALL neither add to the streak nor break it.

#### Scenario: Weekend
- **WHEN** Friday was good and Monday is good
- **THEN** the streak grew by two

#### Scenario: Nothing to do
- **WHEN** nothing was your move on Tuesday
- **THEN** the streak is the same as on Monday

### Requirement: Also while closed
The system SHALL judge days on which the dashboard was closed as soon as it's opened again, from what happened on GitHub.

#### Scenario: Back after a week
- **WHEN** you open the dashboard after five working days
- **THEN** each of those days has been judged

### Requirement: Judged by facts
Waiting for a person's reply to Claude's question SHALL count as your move. Time in which Claude is working or watching SHALL NOT count as waiting for you.

#### Scenario: Claude answered
- **WHEN** Claude answered all comments within the hour while you were in a meeting
- **THEN** the day is good
