# claude-sessions Specification

## ADDED Requirements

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
