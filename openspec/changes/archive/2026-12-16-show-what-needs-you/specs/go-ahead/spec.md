# Spec Delta

## ADDED Requirements

### Requirement: Deciding in the dashboard
The dashboard SHALL show a hold with the commit, what will happen and, for an approval, the text that will be posted. It SHALL ask for confirmation once before it passes a go-ahead on. It SHALL stop offering the decision within one minute after the hold has gone, and offer to start again.

#### Scenario: Ready to merge
- **WHEN** you choose "go ahead" and confirm
- **THEN** Claude merges that commit

#### Scenario: Session gone
- **WHEN** the session that holds is closed
- **THEN** the decision is no longer offered, and starting again is
