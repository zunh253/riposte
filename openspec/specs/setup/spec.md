# setup Specification

## Purpose

Get from installed to useful in under two minutes, and find out quickly what's wrong when something is.

## Requirements

### Requirement: Proposing a configuration
`setup` SHALL propose teams, repositories, folders and Rex sessions from what it finds on the computer and in recent pull requests. It SHALL show the full proposal and save it only after confirmation.

#### Scenario: First run
- **WHEN** there is no configuration and `setup` runs
- **THEN** it shows a complete proposal and asks before writing anything

#### Scenario: Cancelled
- **WHEN** the proposal is declined
- **THEN** no file is created or changed

#### Scenario: No folder found
- **WHEN** a repository has no folder on this computer
- **THEN** the proposal has a prepared entry for it, switched off until the folder is filled in

### Requirement: Respecting an existing configuration
When a configuration exists, `setup` SHALL only offer additions and SHALL keep everything that's already there, including comments.

#### Scenario: New repository
- **WHEN** you have a pull request in a repository that the file doesn't know
- **THEN** `setup` offers to add it and changes nothing else

### Requirement: Checking the parts
`doctor` SHALL check the GitHub login, the GitHub CLI, Claude Code, the terminal, the configuration with its folders, and the file permissions. Each problem SHALL come with a fix. It SHALL fail only when something necessary is missing.

#### Scenario: Optional part missing
- **WHEN** you don't use Rex and everything else works
- **THEN** `doctor` explains what it would add, and succeeds

#### Scenario: Wrong folder
- **WHEN** a repository's folder is a clone of another repository
- **THEN** `doctor` names both and how to correct it

#### Scenario: Blocked connection
- **WHEN** a firewall holds back Riposte's connections
- **THEN** `doctor` fails and says what to allow

### Requirement: Opening without a configuration
When the dashboard opens without a configuration, it SHALL offer to run the setup.

#### Scenario: Straight to the dashboard
- **WHEN** `riposte` runs for the first time
- **THEN** it offers the setup and opens the dashboard afterwards
