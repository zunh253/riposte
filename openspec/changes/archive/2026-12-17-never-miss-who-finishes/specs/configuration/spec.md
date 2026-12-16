# configuration Specification

## MODIFIED Requirements

### Requirement: Who finishes by itself
The system SHALL say for which teams Claude merges and approves without asking. The check SHALL list all of them. When a change to the file adds a team, or a repository to such a team, an open dashboard SHALL say so on every screen until you confirm that you've seen it, or until it isn't true any more.

#### Scenario: Changed while the dashboard is open
- **WHEN** team API is changed to finish by itself while the dashboard is open
- **THEN** the dashboard says that Claude now merges and approves by itself for API

#### Scenario: You look away
- **WHEN** that happens while you're somewhere else, and the file changes again before you return
- **THEN** the dashboard still says it, and one key or tap confirms that you've seen it

#### Scenario: Changed back
- **WHEN** team API is changed back before you confirmed
- **THEN** the dashboard doesn't say it any more

#### Scenario: A repository joins
- **WHEN** Claude already finishes by itself for API, and acme/billing is added to that team
- **THEN** the dashboard says that Claude now merges and approves by itself for acme/billing

#### Scenario: Checked later
- **WHEN** it was changed while the dashboard was closed, and you check the configuration
- **THEN** the check lists API
