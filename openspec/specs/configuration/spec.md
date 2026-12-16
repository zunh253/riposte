# configuration Specification

## Purpose

Hold everything that differs between people in one file: teams, repositories, working hours and preferences.

## Requirements

### Requirement: Teams
The system SHALL assign a pull request to the team whose issue key starts its title. Without a known key, it SHALL use the team that lists the repository. A pull request that matches neither SHALL be shown without a team.

#### Scenario: Key wins over repository
- **WHEN** a pull request titled "API-12: Add limits" is in a repository of team WEB
- **THEN** it belongs to team API

#### Scenario: No key
- **WHEN** the title has no key and the repository belongs to team WEB
- **THEN** it belongs to team WEB

#### Scenario: Unknown
- **WHEN** neither matches
- **THEN** it's shown under all teams and under none in particular

### Requirement: Helpful mistakes
When the file has an unknown setting or an invalid value, the system SHALL refuse it and name the line, what's wrong and, for a likely typo, the setting that was probably meant.

#### Scenario: Typo
- **WHEN** the file contains `respond_witin`
- **THEN** the message names the line and suggests `respond_within`

### Requirement: Sensible without settings
Every setting except whose repositories to look at SHALL have a default.

#### Scenario: Smallest file
- **WHEN** the file only says whose repositories to look at
- **THEN** the dashboard works, and starting a session explains that the repository has no folder yet

### Requirement: Working time
The system SHALL measure response times in working hours, using the configured days, hours and days off in local time.

#### Scenario: Over the weekend
- **WHEN** a request arrives on Friday one hour before work ends, and is answered on Monday one hour after work starts
- **THEN** the response time is two hours

### Requirement: Changes while running
The dashboard SHALL apply changes to the file without a restart. If the new file is invalid, it SHALL keep the previous settings and show the mistake.

#### Scenario: Broken edit
- **WHEN** the file is saved with a mistake while the dashboard is open
- **THEN** the dashboard keeps working with the old settings and shows the line with the mistake

### Requirement: Help on the command line
The system SHALL explain every setting of the installed version, say where the file is, and check the file together with its folders, each with a command. None of them SHALL change anything or need the network. The check SHALL fail when the file can't be used.

#### Scenario: A mistake
- **WHEN** the file contains `qiet` and you check it
- **THEN** the check fails, names the line and suggests `quiet`

#### Scenario: A folder that isn't there
- **WHEN** a repository's folder doesn't exist
- **THEN** the check says so and doesn't fail, because everything else works

### Requirement: Who finishes by itself
The system SHALL say for which teams Claude merges and approves without asking. The check SHALL list all of them. When a change to the file adds a team, or a repository to such a team, an open dashboard SHALL say so on every screen until you confirm that you've seen it, or until it isn't true any more.

#### Scenario: Changed while the dashboard is open
- **WHEN** team API is changed to finish by itself while the dashboard is open
- **THEN** the dashboard says that Claude now merges and approves by itself for API

#### Scenario: You look away
- **WHEN** that happens while you're somewhere else, and the file changes again before you return
- **THEN** the dashboard still says it, and one key or tap confirms that you've seen it

#### Scenario: Changed back
- **WHEN** team API is changed back before you confirmed
- **THEN** the dashboard doesn't say it any more

#### Scenario: A repository joins
- **WHEN** Claude already finishes by itself for API, and acme/billing is added to that team
- **THEN** the dashboard says that Claude now merges and approves by itself for acme/billing

#### Scenario: Checked later
- **WHEN** it was changed while the dashboard was closed, and you check the configuration
- **THEN** the check lists API
