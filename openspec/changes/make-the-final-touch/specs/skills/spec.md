# Spec Delta

## ADDED Requirements

### Requirement: Hold or auto
Both skills SHALL accept a hold mode at the start. Without it, they SHALL merge or approve by themselves once everything is in order. The session SHALL say at the start which mode it's in.

#### Scenario: Started by hand
- **WHEN** you type `/defend` without anything else
- **THEN** it merges by itself when ready, and says so at the start

#### Scenario: Started with hold
- **WHEN** a session starts with `/defend` and hold
- **THEN** it says that it will wait for your final touch
