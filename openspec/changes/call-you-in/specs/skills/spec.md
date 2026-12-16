# Spec Delta

## ADDED Requirements

### Requirement: Going on by default
Both skills SHALL go on by themselves and SHALL NOT ask about anything the code, the issue, the repository's rules or the skill can answer. That includes nits, style, the choice between two equal solutions, flaky checks and conflicts that can be resolved.

#### Scenario: A nit
- **WHEN** a reviewer suggests a better name for a variable
- **THEN** Claude changes it and answers, without calling you in

#### Scenario: A reviewer is wrong
- **WHEN** a comment claims a bug and a test proves that there's none
- **THEN** Claude answers with the proof, without calling you in

### Requirement: When a person is really needed
Both skills SHALL call you in, and only then, when:

- what the product should do is open, and neither the issue nor the spec settles it
- two people want opposite things, or the same point comes back a third time
- something is risky and can't be verified or undone, such as a data migration or an access rule
- only you can do it, such as giving a permission, or a step outside the repository

#### Scenario: A product question
- **WHEN** a reviewer asks whether the export should include archived items and the issue says nothing about it
- **THEN** Claude calls you in

#### Scenario: A risky approval
- **WHEN** everything is fixed, but the pull request deletes customer data in a migration that can't be tried out
- **THEN** Claude calls you in instead of approving

#### Scenario: Still failing
- **WHEN** a check keeps failing because a secret is missing
- **THEN** Claude calls you in and says which one, where, and who can add it
