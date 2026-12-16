# Spec Delta

## Purpose

Start the Claude session that works on a pull request, always know what it's doing, and get to it with one key.

## ADDED Requirements

### Requirement: Starting a session
The system SHALL start the attack skill only for a teammate's pull request and the defend skill only for your own, in the repository's folder, with hold or auto as chosen. Without a choice, it SHALL use the team's default, which is hold.

#### Scenario: Attack
- **WHEN** you start an attack on acme/web-app#95
- **THEN** a Claude session opens in that repository's folder with the attack skill, the link and hold

#### Scenario: Your focus stays
- **WHEN** a session starts from the dashboard
- **THEN** the dashboard stays in front and shows the session as starting

#### Scenario: No folder
- **WHEN** the repository has no folder in the configuration
- **THEN** nothing starts, and the message names the setting to add

### Requirement: One session per pull request
The system SHALL NOT start a second session for a pull request and role that already has a live one. It SHALL offer to go to that one.

#### Scenario: Pressed twice
- **WHEN** you press the key for attack twice in a row
- **THEN** only one session starts

### Requirement: Sessions started by hand
The system SHALL recognise a session that you started yourself with one of the skills, as soon as the skill has looked at the pull request.

#### Scenario: Typed in a tab
- **WHEN** you type `/defend` in a tab of your own
- **THEN** the dashboard shows that session with its pull request, and can go to it

### Requirement: Knowing what Claude does
The system SHALL show for each session whether Claude is working, watching for news, asking for something, holding, or stopped, within five seconds after it changes.

#### Scenario: Permission
- **WHEN** Claude asks for permission
- **THEN** the pull request becomes your move and says that Claude asks for permission

#### Scenario: Stopped halfway
- **WHEN** Claude ends its turn and nothing is waiting for news
- **THEN** the pull request becomes your move and says that Claude stopped

### Requirement: Going to a session
You SHALL be able to open a pull request's session with one key or tap.

#### Scenario: One key
- **WHEN** you choose to go to the session
- **THEN** you can type to Claude without any further step, or you're told the one step that's missing

### Requirement: Stopping a session
The system SHALL stop a session only after you confirm. The conversation SHALL stay available in Claude Code.

#### Scenario: Stop
- **WHEN** you stop a session and confirm
- **THEN** it ends, and the pull request offers to start again
