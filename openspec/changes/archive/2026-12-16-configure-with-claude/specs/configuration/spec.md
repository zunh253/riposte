# configuration Specification

## ADDED Requirements

### Requirement: Help on the command line
The system SHALL explain every setting of the installed version, say where the file is, and check the file together with its folders, each with a command. None of them SHALL change anything or need the network. The check SHALL fail when the file can't be used.

#### Scenario: A mistake
- **WHEN** the file contains `qiet` and you check it
- **THEN** the check fails, names the line and suggests `quiet`

#### Scenario: A folder that isn't there
- **WHEN** a repository's folder doesn't exist
- **THEN** the check says so and doesn't fail, because everything else works

### Requirement: Who finishes by itself
The system SHALL say for which teams Claude merges and approves without asking. The dashboard SHALL say so when a change to the file adds one, and the check SHALL list all of them.

#### Scenario: Changed while the dashboard is open
- **WHEN** team API is changed to finish by itself while the dashboard is open
- **THEN** the dashboard says that Claude now merges and approves by itself for API

#### Scenario: Checked later
- **WHEN** it was changed while the dashboard was closed, and you check the configuration
- **THEN** the check lists API
