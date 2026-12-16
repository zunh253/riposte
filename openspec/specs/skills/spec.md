# skills Specification

## Purpose

Keep the `/attack` and `/defend` skills and the commands they depend on in step, without ever losing someone's own changes.

## Requirements

### Requirement: Until it's merged
Both skills SHALL stay on a pull request until it's merged or closed, or until you stop them. An approval SHALL NOT end the work. `/attack` SHALL leave the merge to the author.

#### Scenario: Approved, then changed
- **WHEN** Claude approved Jonas's pull request and Jonas pushes another commit
- **THEN** Claude checks what's new, and approves again or requests changes

#### Scenario: Approval reset without new code
- **WHEN** an approval is dismissed and only the base branch was merged in
- **THEN** Claude approves again and says that nothing else changed

#### Scenario: Author takes a day
- **WHEN** Jonas merges a day after the approval
- **THEN** the session was still waiting, and ends with its report

### Requirement: A report with numbers
After the merge, both skills SHALL report who merged it and when, the number of rounds, points and approvals, how many approvals were reset, the time from opening to merging and to the first review, and a short history with names. Numbers that can't be found SHALL be left out, not estimated.

#### Scenario: Reviewer's report
- **WHEN** a pull request was approved, reset by a push, approved again and merged
- **THEN** the report says two approvals with one reset, and has a line for each step

#### Scenario: Closed
- **WHEN** a pull request is closed without a merge
- **THEN** the report says so in its headline and names who closed it

### Requirement: Installing
`skills install` SHALL put both skills where Claude Code finds them for every project, each marked with the program's version. Running it again SHALL change nothing when they're current.

#### Scenario: New computer
- **WHEN** neither skill is installed
- **THEN** both are available in a new Claude Code session afterwards

#### Scenario: Already current
- **WHEN** both skills match the program
- **THEN** nothing is written and the command says so

### Requirement: Respecting edits
When an installed skill differs from what Riposte wrote, the system SHALL show the difference and ask before replacing it, and SHALL keep a copy of the old one where Claude Code doesn't pick it up.

#### Scenario: Edited by hand
- **WHEN** you changed `/defend` and run `skills install`
- **THEN** you see your changes and decide

#### Scenario: No one to ask
- **WHEN** it runs without a terminal and a skill was edited
- **THEN** it changes nothing and fails with an explanation

### Requirement: Noticing a mismatch
When the installed skills come from another version and their text has changed since, the commands that a skill calls SHALL still answer, and SHALL name the command that updates the skills.

#### Scenario: Old skill, new program
- **WHEN** a session with an older skill calls `state`
- **THEN** the answer is complete and ends with the hint

#### Scenario: New program, same skills
- **WHEN** the program is newer but its skills are the same
- **THEN** there's no hint

### Requirement: Replacing other skills of the same name
A skill with the same name that didn't come from Riposte SHALL be treated like an edited one. The system SHALL leave every other file in a skill's folder alone.

#### Scenario: A session is still using an older skill
- **WHEN** a session waits through a script in the folder of the skill that gets replaced
- **THEN** the script is still there and the session goes on

### Requirement: Part of the setup
`setup` SHALL offer to install the skills, and `doctor` SHALL check that the installed skills match the program.

#### Scenario: Outdated skills
- **WHEN** the installed skills don't match the program
- **THEN** `doctor` names the command that updates them

### Requirement: Hold or auto
Both skills SHALL accept a hold mode at the start. Without it, they SHALL merge or approve by themselves once everything is in order. The session SHALL say at the start which mode it's in.

#### Scenario: Started by hand
- **WHEN** you type `/defend` without anything else
- **THEN** it merges by itself when ready, and says so at the start

#### Scenario: Started with hold
- **WHEN** a session starts with `/defend` and hold
- **THEN** it says that it will wait for your go-ahead
