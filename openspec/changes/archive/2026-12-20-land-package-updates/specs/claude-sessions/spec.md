# Spec Delta

## MODIFIED Requirements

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
