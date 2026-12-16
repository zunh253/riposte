# terminals Specification

## Purpose

Make the most of Rex when it's there, and offer every feature in other terminals as well.

## Requirements

### Requirement: In Rex
In Rex, a session SHALL open as a tab in the Rex session that belongs to the repository. If that session doesn't exist, the system SHALL create it.

#### Scenario: Known repository
- **WHEN** you start a session for a repository whose Rex session is open
- **THEN** the new tab appears there

#### Scenario: No session yet
- **WHEN** the repository has no Rex session
- **THEN** one is created with the configured name

### Requirement: Across Rex sessions
The system SHALL know the state of Claude in every Rex session and every other terminal on the computer.

#### Scenario: Another session
- **WHEN** Claude asks a question in a tab of another Rex session
- **THEN** the session is listed with that question

### Requirement: Without Remote Control
When Rex doesn't allow switching sessions from outside, going to a tab SHALL bring that tab to the front of its session and name the session to open. The system SHALL NOT change Rex's settings.

#### Scenario: Remote Control is off
- **WHEN** you go to a tab in another Rex session
- **THEN** you're told which session to open, and the right tab is in front there

### Requirement: In other terminals
Without Rex, a session SHALL run as a Claude Code background session. Going to it SHALL open it in the same terminal. A session in a window that can't be reached SHALL be named as such.

#### Scenario: There and back
- **WHEN** you go to a session in a terminal that isn't Rex and leave it again
- **THEN** you're back where you were, and the session goes on

#### Scenario: A window of its own
- **WHEN** you started Claude by hand in another window of such a terminal, and go to it
- **THEN** you're told that only you can open that window
