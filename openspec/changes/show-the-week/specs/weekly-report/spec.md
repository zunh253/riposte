# Spec Delta

## Purpose

Turn a week's facts into a one-page draft for yourself that you can finish in two minutes.

## ADDED Requirements

### Requirement: Writing the report
When you ask for it, the system SHALL write a page about the chosen week with what was shipped, reviewed and stuck, and what comes next, grouped by team and with links. It SHALL save it as a text file that only you can read, and open it on request.

#### Scenario: This week
- **WHEN** you ask for the report on Friday
- **THEN** a draft for this week is ready within a minute, and the screen says where it is

#### Scenario: Edited before
- **WHEN** a report for that week exists and you changed it
- **THEN** the new draft gets its own file and yours stays as it is

### Requirement: Only facts
Every pull request and number in the draft SHALL come from the collected facts. Anything that doesn't SHALL be marked for you to check.

#### Scenario: Invented number
- **WHEN** the draft mentions a number that isn't in the facts
- **THEN** it's clearly marked in the file

### Requirement: Without Claude
When Claude isn't available, the system SHALL write the report from the facts alone and say so.

#### Scenario: No connection
- **WHEN** Claude can't be reached
- **THEN** you still get a file with all the facts, in lists

### Requirement: Friday's reminder
On the last working day of the week, from three hours before work ends, the system SHALL say once that the report can be written. It SHALL NOT write one by itself.

#### Scenario: Friday afternoon
- **WHEN** it's Friday 14:00, work ends at 17:00, and there's no report for this week
- **THEN** the header offers to write it

#### Scenario: Already written
- **WHEN** this week's report exists
- **THEN** there's no reminder

### Requirement: Never sent
The system SHALL NOT send a report anywhere.

#### Scenario: After writing
- **WHEN** a report is finished
- **THEN** it exists only as a file on your computer
