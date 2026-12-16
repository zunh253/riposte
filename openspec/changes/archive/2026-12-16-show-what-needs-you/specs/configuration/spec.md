# Spec Delta

## ADDED Requirements

### Requirement: Changes while running
The dashboard SHALL apply changes to the file without a restart. If the new file is invalid, it SHALL keep the previous settings and show the mistake.

#### Scenario: Broken edit
- **WHEN** the file is saved with a mistake while the dashboard is open
- **THEN** the dashboard keeps working with the old settings and shows the line with the mistake
