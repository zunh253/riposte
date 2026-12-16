# Spec Delta

## Purpose

Let Claude work on its own, and make it visible on the pull request when a person is really needed.

## ADDED Requirements

### Requirement: A question that can be answered
When Claude calls you in, it SHALL give a question, two to four options and the one it recommends. The question SHALL make sense without opening the pull request. An empty question or one without options SHALL be refused.

#### Scenario: Opposite wishes
- **WHEN** Mina wants to keep the old name and Jonas wants the new one
- **THEN** Claude asks which one it should be, with both as options and its recommendation

### Requirement: The work goes on
Calling you in SHALL NOT stop the session. Claude SHALL go on with everything that doesn't depend on the answer.

#### Scenario: One of five points
- **WHEN** one of five review points needs your decision
- **THEN** Claude fixes and answers the other four meanwhile

### Requirement: Visible in the dashboard
A pull request with an open question SHALL need you, also while Claude is working on it. The list SHALL show the question as its sentence and how long it has been open. The details SHALL show it in full, with the options and the recommendation.

#### Scenario: While Claude works
- **WHEN** a question is open and Claude fixes other points on the same pull request
- **THEN** it's listed under "needs you" with the question

#### Scenario: Two questions
- **WHEN** two questions are open on one pull request
- **THEN** the list shows the older one and that there's another, and the details show both

### Requirement: Answering
You SHALL be able to choose an option or write your own answer in the dashboard, or answer in the session. A waiting session SHALL receive an answer from the dashboard within five seconds.

#### Scenario: One key
- **WHEN** you choose an option in the dashboard while the session is waiting
- **THEN** Claude receives it, acts on it and says what it did

#### Scenario: No session any more
- **WHEN** you answer after the session has ended
- **THEN** the answer is kept, and the next session on that pull request receives it

### Requirement: Open until it's settled
A question SHALL stay open until you answer or dismiss it, until Claude withdraws it because it settled itself, or until the pull request is merged or closed. It SHALL survive a closed tab and a restart.

#### Scenario: Tab closed
- **WHEN** you close Claude's tab without answering
- **THEN** the pull request still needs you with the same question

#### Scenario: Reviewers agree
- **WHEN** Mina and Jonas agree before you answer
- **THEN** Claude withdraws the question and goes on
