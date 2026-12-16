# Spec Delta

## ADDED Requirements

### Requirement: Visible in the dashboard
A pull request with an open question SHALL need you, also while Claude is working on it. The list SHALL show the question as its sentence and how long it has been open. The details SHALL show it in full, with the options and the recommendation.

#### Scenario: While Claude works
- **WHEN** a question is open and Claude fixes other points on the same pull request
- **THEN** it's listed under "needs you" with the question

#### Scenario: Two questions
- **WHEN** two questions are open on one pull request
- **THEN** the list shows the older one and that there's another, and the details show both

### Requirement: Answering in the dashboard
You SHALL be able to choose an option with one key or tap, write your own answer, or leave the decision to Claude.

#### Scenario: One key
- **WHEN** you choose an option in the dashboard
- **THEN** the question is answered, and the pull request is with Claude again
