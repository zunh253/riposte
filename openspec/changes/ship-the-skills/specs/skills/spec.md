# Spec Delta

## Purpose

Keep the `/attack` and `/defend` skills and the commands they depend on in step, without ever losing someone's own changes.

## ADDED Requirements

### Requirement: Installing
`skills install` SHALL put both skills where Claude Code finds them for every project, each marked with the program's version. Running it again SHALL change nothing when they're current.

#### Scenario: New computer
- **WHEN** neither skill is installed
- **THEN** both are available in a new Claude Code session afterwards

#### Scenario: Already current
- **WHEN** both skills match the program
- **THEN** nothing is written and the command says so

### Requirement: Respecting edits
When an installed skill differs from what Riposte wrote, the system SHALL show the difference and ask before replacing it, and SHALL keep a copy of the old one.

#### Scenario: Edited by hand
- **WHEN** you changed `/defend` and run `skills install`
- **THEN** you see your changes and decide

#### Scenario: No one to ask
- **WHEN** it runs without a terminal and a skill was edited
- **THEN** it changes nothing and fails with an explanation

### Requirement: Noticing a mismatch
When a skill calls a command and its version doesn't match the program, the system SHALL still answer, and SHALL name the command that updates the skills.

#### Scenario: Old skill, new program
- **WHEN** a session with an older skill calls `state`
- **THEN** the answer is complete and ends with the hint

### Requirement: Safe switching
Before it replaces a version of the skills that works without Riposte, the system SHALL list the sessions that still use it and ask.

#### Scenario: Session still waiting
- **WHEN** a session is waiting through the old script
- **THEN** the installer names its pull request and asks before going on
