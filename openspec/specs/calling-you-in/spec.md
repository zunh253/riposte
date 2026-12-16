# calling-you-in Specification

## Purpose

Let Claude work on its own, and make it visible on the pull request when a person is really needed.

## Requirements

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

### Requirement: The answer gets back
A waiting session SHALL receive your answer within five seconds, before anything else and only once. You SHALL be able to leave the decision to Claude, which then follows its recommendation. An answer that you give in the session SHALL close the question as well.

#### Scenario: While Claude waits
- **WHEN** you answer while the session is waiting for news
- **THEN** Claude receives the answer, acts on it and says what it did

#### Scenario: No session any more
- **WHEN** you answer after the session has ended
- **THEN** the answer is kept, and the next session on that pull request receives it

#### Scenario: Left to Claude
- **WHEN** you leave the decision to Claude
- **THEN** Claude goes on with the option it recommended

### Requirement: Open until it's settled
A question SHALL stay open until you answer it or leave it to Claude, until Claude withdraws it because it settled itself, or until the pull request is merged or closed. It SHALL survive a closed tab and a restart.

#### Scenario: Tab closed
- **WHEN** you close Claude's tab without answering
- **THEN** the question is still open, and the next session is told about it

#### Scenario: Reviewers agree
- **WHEN** Mina and Jonas agree before you answer
- **THEN** Claude withdraws the question and goes on

### Requirement: In the history
The history of a pull request SHALL say what Claude asked, what you answered, and when.

#### Scenario: Afterwards
- **WHEN** Claude asked, you answered, and you look at the history later
- **THEN** both are there with their times, between what happened on GitHub
