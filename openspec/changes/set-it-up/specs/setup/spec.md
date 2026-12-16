# Spec Delta

## Purpose

Get from installed to useful in under two minutes, and find out quickly what's wrong when something is.

## ADDED Requirements

### Requirement: Proposing a configuration
`setup` SHALL propose teams, repositories, folders and Rex sessions from what it finds on the computer and in recent pull requests. It SHALL show the full proposal and save it only after confirmation.

#### Scenario: First run
- **WHEN** there is no configuration and `setup` runs
- **THEN** it shows a complete proposal and asks before writing anything

#### Scenario: Cancelled
- **WHEN** the proposal is declined
- **THEN** no file is created or changed

### Requirement: Respecting an existing configuration
When a configuration exists, `setup` SHALL only offer additions and SHALL keep everything that's already there, including comments.

#### Scenario: New repository
- **WHEN** you have a pull request in a repository that the file doesn't know
- **THEN** `setup` offers to add it and changes nothing else

### Requirement: Opening without a configuration
When the dashboard opens without a configuration, it SHALL offer to run the setup.

#### Scenario: Straight to the dashboard
- **WHEN** `riposte` runs for the first time
- **THEN** it offers the setup and opens the dashboard afterwards

### Requirement: Checking the parts
`doctor` SHALL check the GitHub login, Claude Code, the terminal, the installed skills, the folders and the file permissions. Each problem SHALL come with a fix. It SHALL fail only when something necessary is missing.

#### Scenario: Optional part missing
- **WHEN** Remote Control is off in Rex and everything else works
- **THEN** `doctor` explains what it would add, and succeeds

#### Scenario: Outdated skills
- **WHEN** the installed skills don't match the program
- **THEN** `doctor` names the command that updates them
