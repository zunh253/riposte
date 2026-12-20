# Spec Delta

## ADDED Requirements

### Requirement: An update waits for its merge
Without a session, an approved update that's ready to merge SHALL need you and say so, because its bot won't merge it. When GitHub is set to merge it by itself, it SHALL be waiting instead.

#### Scenario: Approved and green
- **WHEN** you approved an update by Renovate, and its required checks are green
- **THEN** it needs you and says that it's ready to merge

#### Scenario: GitHub merges it
- **WHEN** an approved update has GitHub's automatic merge turned on
- **THEN** it's waiting
