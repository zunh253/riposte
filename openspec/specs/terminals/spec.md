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

### Requirement: Leaving the dashboard and coming back
Without Rex, going to a session SHALL pause the dashboard, and leaving the session SHALL bring it back.

#### Scenario: There and back
- **WHEN** you go to a session from the dashboard in another terminal than Rex and leave it again
- **THEN** the dashboard is back, with the same pull request selected

### Requirement: Links on the device in use
Links SHALL open on the device that shows the dashboard. If that device doesn't allow it, the system SHALL say so instead of opening the page elsewhere.

#### Scenario: On the phone
- **WHEN** you tap a pull request's link in the phone app
- **THEN** it opens on the phone

#### Scenario: A phone that doesn't allow it
- **WHEN** you press "Browser" on a phone without Remote Control
- **THEN** nothing opens on your computer, and you're told to tap the link

### Requirement: From any tab
In Rex, the system SHALL offer a shortcut that lists what needs you in Rex's command palette and goes to the chosen one. It SHALL work while the dashboard is closed. The system SHALL NOT change Rex's configuration by itself.

#### Scenario: Shortcut
- **WHEN** you press the shortcut in any tab and choose a pull request
- **THEN** you arrive at its session, or its page if it has none

### Requirement: A tab you recognise
The title of the dashboard's tab SHALL start with its sign, followed by how many pull requests wait for you, if any. With emojis switched off, it SHALL start with the number or the name.

#### Scenario: Among many tabs
- **WHEN** two pull requests wait for you and you look at your tabs
- **THEN** the dashboard's tab starts with its sign and the number 2
