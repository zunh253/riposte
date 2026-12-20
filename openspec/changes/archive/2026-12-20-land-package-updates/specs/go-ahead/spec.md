# Spec Delta

## ADDED Requirements

### Requirement: One go-ahead for an update
For an update, Claude SHALL hold once, before the approval. The hold SHALL show the approval text and what the merge does, and one go-ahead SHALL cover both for that commit. The missing approval SHALL NOT count as a reason why the update isn't ready.

#### Scenario: Ready
- **WHEN** you give the go-ahead for an update and nothing has changed
- **THEN** Claude approves that commit and merges it, without asking again

#### Scenario: The merge is refused
- **WHEN** Claude approved after your go-ahead, and GitHub refuses the merge because the base branch moved
- **THEN** Claude gets the update brought up to date, and holds again before it approves and merges the new commit
