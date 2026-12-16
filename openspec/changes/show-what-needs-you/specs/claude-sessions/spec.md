# Spec Delta

## ADDED Requirements

### Requirement: Sessions in the dashboard
The dashboard SHALL show what Claude does on each pull request within five seconds after it changes. A pull request SHALL need you when Claude asks for something, holds, or stopped. Starting, going to and stopping a session SHALL each take one key or tap, plus the confirmation for stopping.

#### Scenario: Permission
- **WHEN** Claude asks for permission
- **THEN** the pull request needs you and says that Claude asks for permission

#### Scenario: Starting
- **WHEN** you start a session from the dashboard
- **THEN** the dashboard stays in front and shows it as starting
