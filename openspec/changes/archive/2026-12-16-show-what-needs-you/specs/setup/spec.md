# Spec Delta

## ADDED Requirements

### Requirement: Opening without a configuration
When the dashboard opens without a configuration, it SHALL offer to run the setup.

#### Scenario: Straight to the dashboard
- **WHEN** `riposte` runs for the first time
- **THEN** it offers the setup and opens the dashboard afterwards
