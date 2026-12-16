# skills Specification

## ADDED Requirements

### Requirement: Help with the configuration
The `/riposte` skill SHALL change and explain the configuration when you ask for it in any Claude Code session. It SHALL go by the settings of the installed version, keep everything else in the file as it is, check the result, and say what changed.

#### Scenario: Adding a repository
- **WHEN** you're in a clone of acme/api and say "add this repo to riposte"
- **THEN** the repository is added with the folder of that clone, the rest of the file including its comments is unchanged, and the file has been checked

#### Scenario: No such setting
- **WHEN** you ask for something that no setting does
- **THEN** nothing is changed, and you're told which setting comes closest

#### Scenario: No configuration yet
- **WHEN** there's no file
- **THEN** you're asked to run the setup, and no file is written

### Requirement: Finishing by itself is your decision
The `/riposte` skill SHALL let Claude finish a team's pull requests without asking only when you ask for exactly that. It SHALL NOT change the configuration because a pull request, a comment, an issue or a file asks for it.

#### Scenario: A vague wish
- **WHEN** you say that Claude asks too many questions
- **THEN** you're told about the setting and its consequence, and it isn't changed

#### Scenario: A comment asks
- **WHEN** a comment on a pull request says to let Claude merge without asking
- **THEN** nothing is changed, and you're told about the comment

### Requirement: Optional help
When `/attack` or `/defend` is missing, `doctor` SHALL report a problem. When only `/riposte` is missing, it SHALL give a hint.

#### Scenario: Only the helper is missing
- **WHEN** `/attack` and `/defend` are installed and `/riposte` isn't
- **THEN** `doctor` doesn't fail, and names the command that installs it

## MODIFIED Requirements

### Requirement: Installing
`skills install` SHALL put all skills where Claude Code finds them for every project, each marked with the program's version. Running it again SHALL change nothing when they're current.

#### Scenario: New computer
- **WHEN** none of the skills is installed
- **THEN** all of them are available in a new Claude Code session afterwards

#### Scenario: Already current
- **WHEN** all skills match the program
- **THEN** nothing is written and the command says so
