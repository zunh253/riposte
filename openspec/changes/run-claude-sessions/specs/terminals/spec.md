# Spec Delta

## Purpose

Make the most of Rex when it's there, and offer every feature in other terminals as well.

## ADDED Requirements

### Requirement: In Rex
In Rex, a session SHALL open as a tab in the Rex session that belongs to the repository. If that session doesn't exist, the system SHALL create it.

#### Scenario: Known repository
- **WHEN** you start a session for a repository whose Rex session is open
- **THEN** the new tab appears there

#### Scenario: No session yet
- **WHEN** the repository has no Rex session
- **THEN** one is created with the configured name

### Requirement: Across Rex sessions
The dashboard SHALL show the state of Claude in every Rex session on the computer, not only in its own.

#### Scenario: Another session
- **WHEN** Claude asks a question in a tab of another Rex session
- **THEN** the dashboard shows it

### Requirement: Without Remote Control
When Rex doesn't allow switching sessions from outside, going to a tab SHALL bring that tab to the front of its session and name the session to open. The system SHALL NOT change Rex's settings.

#### Scenario: Remote Control is off
- **WHEN** you go to a tab in another Rex session
- **THEN** the dashboard says which session to open, and the right tab is in front there

### Requirement: In other terminals
Without Rex, a session SHALL run as a Claude Code background session. Going to it SHALL open it in the same terminal, and leaving it SHALL bring the dashboard back.

#### Scenario: There and back
- **WHEN** you go to a session in a terminal without tabs support and leave it again
- **THEN** the dashboard is back, with the same pull request selected

### Requirement: Links on the device in use
Links SHALL open on the device that shows the dashboard.

#### Scenario: On the phone
- **WHEN** you tap a pull request's link in the phone app
- **THEN** it opens on the phone

### Requirement: From any tab
In Rex, the system SHALL offer a shortcut that lists what needs you in Rex's command palette and goes to the chosen one. It SHALL work while the dashboard is closed.

#### Scenario: Shortcut
- **WHEN** you press the shortcut in any tab and choose a pull request
- **THEN** you arrive at its session, or its page if it has none
