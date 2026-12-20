# claude-sessions Specification

## Purpose

Start the Claude session that works on a pull request, always know what it's doing, and get to it with one key.

## Requirements

### Requirement: Starting a session
The system SHALL start the attack skill only for someone else's pull request, the defend skill only for your own, and the fleche skill only for an update, in the repository's folder, with hold or auto as chosen. Without a choice, it SHALL use the team's default, which is hold.

#### Scenario: Attack
- **WHEN** you start an attack on acme/web-app#95
- **THEN** a Claude session opens in that repository's folder with the attack skill, the link and hold

#### Scenario: Flèche
- **WHEN** you start Flèche on an update by Renovate
- **THEN** a Claude session opens in that repository's folder with the fleche skill, the link and hold

#### Scenario: Flèche on a teammate's pull request
- **WHEN** you start Flèche on a pull request by Jonas
- **THEN** nothing starts, and the message says that it's for updates by bots

#### Scenario: Your focus stays
- **WHEN** a session starts
- **THEN** the tab you're in stays in front, and the session is listed as starting

#### Scenario: No folder
- **WHEN** the repository has no folder in the configuration
- **THEN** nothing starts, and the message names the setting to add

### Requirement: One session per pull request
The system SHALL NOT start a second session for a pull request that already has a live one, whatever its skill. It SHALL offer to go to that one.

#### Scenario: Started twice
- **WHEN** you start an attack on the same pull request twice in a row
- **THEN** only one session starts

#### Scenario: Attack while Flèche is on it
- **WHEN** Flèche works on an update and you start an attack on it
- **THEN** nothing starts, and you can go to the Flèche session

### Requirement: Sessions started by hand
The system SHALL recognise a session that you started yourself with one of the skills, as soon as the skill has looked at the pull request.

#### Scenario: Typed in a tab
- **WHEN** you type `/defend` in a tab of your own
- **THEN** that session is listed with its pull request, and you can go to it

### Requirement: Knowing what Claude does
The system SHALL tell for each session whether Claude is working, watching for news, asking for something, holding, or stopped. A session that has ended SHALL NOT be listed any more.

#### Scenario: Permission
- **WHEN** Claude asks for permission
- **THEN** the session is listed with the words that Claude asks for permission

#### Scenario: Stopped halfway
- **WHEN** Claude ends its turn and nothing is waiting for news
- **THEN** the session is listed with the words that Claude stopped

### Requirement: Going to a session
You SHALL be able to open a pull request's session with one step.

#### Scenario: One step
- **WHEN** you choose to go to the session
- **THEN** you can type to Claude without any further step, or you're told the one step that's missing

### Requirement: Stopping a session
The system SHALL stop a session only after you confirm. The conversation SHALL stay available in Claude Code.

#### Scenario: Stop
- **WHEN** you stop a session and confirm
- **THEN** it ends, and you can start a new one

### Requirement: Sessions in the dashboard
The dashboard SHALL show what Claude does on each pull request within five seconds after it changes. A pull request SHALL need you when Claude asks for something, holds, or stopped. Starting, going to and stopping a session SHALL each take one key or tap, plus the confirmation for stopping.

#### Scenario: Permission
- **WHEN** Claude asks for permission
- **THEN** the pull request needs you and says that Claude asks for permission

#### Scenario: Starting
- **WHEN** you start a session from the dashboard
- **THEN** the dashboard stays in front and shows it as starting

#### Scenario: An update
- **WHEN** you select an update without a session
- **THEN** Flèche is the main button, attack is offered next to it, and defend isn't offered

### Requirement: Only with a skill that fits
The system SHALL start a session only when its skill is installed. With hold, it SHALL also make sure that the installed skill knows how to hold. Otherwise nothing SHALL start, and the message SHALL name the command that installs the right one.

#### Scenario: Not installed
- **WHEN** you start a defence and `/defend` isn't installed
- **THEN** nothing starts, and the message names the command that installs it

#### Scenario: A skill that would merge by itself
- **WHEN** the installed `/defend` came from somewhere else and can't hold, and you start it with hold
- **THEN** nothing starts, and the message says that it can't wait for your go-ahead

#### Scenario: Your own changes
- **WHEN** you edited `/defend` and it can still hold
- **THEN** the session starts
