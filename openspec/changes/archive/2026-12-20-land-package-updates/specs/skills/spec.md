# Spec Delta

## MODIFIED Requirements

### Requirement: Until it's merged
All three skills SHALL stay on a pull request until it's merged or closed, or until you stop them. An approval SHALL NOT end the work. `/attack` SHALL leave the merge to the author. `/fleche` SHALL merge by itself, because the bot that opened the update doesn't.

#### Scenario: Approved, then changed
- **WHEN** Claude approved Jonas's pull request and Jonas pushes another commit
- **THEN** Claude checks what's new, and approves again or requests changes

#### Scenario: Approval reset without new code
- **WHEN** an approval is dismissed and only the base branch was merged in
- **THEN** Claude approves again and says that nothing else changed

#### Scenario: Author takes a day
- **WHEN** Jonas merges a day after the approval
- **THEN** the session was still waiting, and ends with its report

#### Scenario: An update
- **WHEN** Claude approved an update and nothing else is needed
- **THEN** Claude merges it

### Requirement: A report with numbers
After the merge, all three skills SHALL report who merged it and when, the number of rounds, points and approvals, how many approvals were reset, the time from opening to merging and to the first review, and a short history with names. Numbers that can't be found SHALL be left out, not estimated.

#### Scenario: Reviewer's report
- **WHEN** a pull request was approved, reset by a push, approved again and merged
- **THEN** the report says two approvals with one reset, and has a line for each step

#### Scenario: Closed
- **WHEN** a pull request is closed without a merge
- **THEN** the report says so in its headline and names who closed it

### Requirement: Hold or auto
All three skills SHALL accept a hold mode at the start. Without it, they SHALL merge or approve by themselves once everything is in order. The session SHALL say at the start which mode it's in.

#### Scenario: Started by hand
- **WHEN** you type `/defend` without anything else
- **THEN** it merges by itself when ready, and says so at the start

#### Scenario: Started with hold
- **WHEN** a session starts with `/defend` and hold
- **THEN** it says that it will wait for your go-ahead

### Requirement: Going on by default
All three skills SHALL go on by themselves and SHALL NOT ask about anything the code, the issue, the repository's rules or the skill can answer. That includes nits, style, the choice between two equal solutions, flaky checks and conflicts that can be resolved.

#### Scenario: A nit
- **WHEN** a reviewer suggests a better name for a variable
- **THEN** Claude changes it and answers, without calling you in

#### Scenario: A reviewer is wrong
- **WHEN** a comment claims a bug and a test proves that there's none
- **THEN** Claude answers with the proof, without calling you in

### Requirement: When a person is really needed
All three skills SHALL call you in, and only then, when:

- what the product should do is open, and neither the issue nor the spec settles it
- two people want opposite things, or the same point comes back a third time
- something is risky and can't be verified or undone, such as a data migration or an access rule
- only you can do it, such as giving a permission, or a step outside the repository
- an update can't be merged without a change by Claude

#### Scenario: A product question
- **WHEN** a reviewer asks whether the export should include archived items and the issue says nothing about it
- **THEN** Claude calls you in

#### Scenario: A risky approval
- **WHEN** everything is fixed, but the pull request deletes customer data in a migration that can't be tried out
- **THEN** Claude calls you in instead of approving

#### Scenario: Still failing
- **WHEN** a check keeps failing because a secret is missing
- **THEN** Claude calls you in and says which one, where, and who can add it

#### Scenario: A fix in an update
- **WHEN** Claude had to change the code to make an update work
- **THEN** Claude calls you in instead of approving its own change

### Requirement: Optional help
When `/attack`, `/defend` or `/fleche` is missing, `doctor` SHALL report a problem. When only `/riposte` is missing, it SHALL give a hint. It SHALL name missing and outdated skills together.

#### Scenario: Only the helper is missing
- **WHEN** `/attack`, `/defend` and `/fleche` are installed and `/riposte` isn't
- **THEN** `doctor` doesn't fail, and names the command that installs it

#### Scenario: Missing and outdated
- **WHEN** `/riposte` is missing and `/attack` is from another version
- **THEN** `doctor` names both

#### Scenario: Flèche is missing
- **WHEN** an older install has `/attack` and `/defend`, but not `/fleche`
- **THEN** `doctor` fails and names the command that installs it
