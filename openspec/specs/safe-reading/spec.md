# safe-reading Specification

## Purpose

Make sure that following a pull request can't change it, and that text written by others can't harm the person reading it.

## Requirements

### Requirement: Read only
The system SHALL NOT change anything on GitHub. The one exception is its own event subscription.

#### Scenario: Every request
- **WHEN** any command or screen of Riposte talks to GitHub
- **THEN** only reading requests leave the program

### Requirement: Cleaning other people's text
The system SHALL remove control characters, terminal escape codes and invisible or direction-changing characters from titles, names, branches and comments before they're shown or stored.

#### Scenario: Escape code in a title
- **WHEN** a title contains a code that would clear the screen
- **THEN** the title is shown without it and the screen stays intact

#### Scenario: Reversed text
- **WHEN** a name contains a character that reverses the writing direction
- **THEN** the name is shown without it

### Requirement: No outside text in commands
The system SHALL start other programs without a shell, and SHALL pass only an owner, repository and number that match GitHub's naming rules.

#### Scenario: Hostile branch name
- **WHEN** a branch name contains shell characters
- **THEN** nothing in it is ever run, because it isn't passed to any program

### Requirement: Keeping secrets out
The system SHALL NOT store, print or log access tokens, and its files SHALL be readable only by their owner.

#### Scenario: Failed request
- **WHEN** GitHub refuses a request
- **THEN** the message explains why and contains no token

#### Scenario: New files
- **WHEN** Riposte creates its database or a report
- **THEN** other users of the computer can't read it

### Requirement: A blocked connection
When no connection to GitHub is possible, the system SHALL say so within 15 seconds, and SHALL mention that a firewall may have to allow it.

#### Scenario: Unknown to the firewall
- **WHEN** a firewall holds back the connection of a newly installed Riposte
- **THEN** the command fails with that explanation instead of hanging

### Requirement: Signed out
When GitHub refuses the login, the system SHALL say so, name the command that fixes it, and end with its own exit code.

#### Scenario: Expired login
- **WHEN** the login has expired
- **THEN** the command names `gh auth login` and ends with exit code 3
