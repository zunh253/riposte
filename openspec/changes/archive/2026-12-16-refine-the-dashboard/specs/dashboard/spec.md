# dashboard Delta

## MODIFIED Requirements

### Requirement: One team at a time
You SHALL be able to limit the dashboard to one team and back to all, by going to the next or previous one or straight to one by its number. Each team SHALL show how many pull requests need you there, also while another team is selected.

#### Scenario: Focus on one team
- **WHEN** you choose team API
- **THEN** only its pull requests are shown, and the other teams keep their counts

#### Scenario: One after the other
- **WHEN** you go to the next team from the last one
- **THEN** all teams are shown again

## ADDED Requirements

### Requirement: A short "done today"
The dashboard SHALL show the five pull requests that were merged last, and how many more there are today. It SHALL show all of them when you ask for it.

#### Scenario: A busy day
- **WHEN** 33 pull requests were merged today
- **THEN** you see the newest five and that there are 28 more, and one key or tap shows them
