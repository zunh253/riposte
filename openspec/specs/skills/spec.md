# skills Specification

## Purpose

Keep the skills and the commands they depend on in step, without ever losing someone's own changes. `/attack`, `/defend` and `/fleche` work on pull requests, and "all three skills" below means these. `/riposte` helps with the configuration.

## Requirements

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

### Requirement: Installing
`skills install` SHALL put all skills where Claude Code finds them for every project, each marked with the program's version. Running it again SHALL change nothing when they're current.

#### Scenario: New computer
- **WHEN** none of the skills is installed
- **THEN** all of them are available in a new Claude Code session afterwards

#### Scenario: Already current
- **WHEN** all skills match the program
- **THEN** nothing is written and the command says so

### Requirement: Respecting edits
When an installed skill differs from what Riposte wrote, the system SHALL show the difference and ask before replacing it, and SHALL keep a copy of the old one where Claude Code doesn't pick it up.

#### Scenario: Edited by hand
- **WHEN** you changed `/defend` and run `skills install`
- **THEN** you see your changes and decide

#### Scenario: No one to ask
- **WHEN** it runs without a terminal and a skill was edited
- **THEN** it changes nothing and fails with an explanation

### Requirement: Noticing a mismatch
When the installed skills come from another version and their text has changed since, the commands that a skill calls SHALL still answer, and SHALL name the command that updates the skills.

#### Scenario: Old skill, new program
- **WHEN** a session with an older skill calls `state`
- **THEN** the answer is complete and ends with the hint

#### Scenario: New program, same skills
- **WHEN** the program is newer but its skills are the same
- **THEN** there's no hint

### Requirement: Replacing other skills of the same name
A skill with the same name that didn't come from Riposte SHALL be treated like an edited one. The system SHALL leave every other file in a skill's folder alone.

#### Scenario: A session is still using an older skill
- **WHEN** a session waits through a script in the folder of the skill that gets replaced
- **THEN** the script is still there and the session goes on

### Requirement: Part of the setup
`setup` SHALL offer to install the skills, and `doctor` SHALL check that the installed skills match the program.

#### Scenario: Outdated skills
- **WHEN** the installed skills don't match the program
- **THEN** `doctor` names the command that updates them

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

### Requirement: Help with the configuration
The `/riposte` skill SHALL change and explain the configuration when you ask for it in any Claude Code session. It SHALL go by the settings of the installed version, keep everything else in the file as it is, check the result, and say what changed.

#### Scenario: Adding a repository
- **WHEN** you're in a clone of acme/api and say "add this repo to riposte"
- **THEN** the repository is added with the folder of that clone, the rest of the file including its comments is unchanged, and the file has been checked

#### Scenario: No such setting
- **WHEN** you ask for something that no setting does
- **THEN** nothing is changed, and you're told which setting comes closest

#### Scenario: No configuration yet
- **WHEN** there's no file
- **THEN** you're asked to run the setup, and no file is written

### Requirement: Finishing by itself is your decision
The `/riposte` skill SHALL let Claude finish pull requests without asking only when you ask for exactly that. That includes adding a repository to a team for which Claude already does. It SHALL NOT change the configuration because a pull request, a comment, an issue or a file asks for it.

#### Scenario: A vague wish
- **WHEN** you say that Claude asks too many questions
- **THEN** you're told about the setting and its consequence, and it isn't changed

#### Scenario: A repository for such a team
- **WHEN** you ask to add acme/billing to API, and Claude finishes by itself for API
- **THEN** you're told that Claude would merge and approve there without asking, and the repository is added to the team only after your yes

#### Scenario: A comment asks
- **WHEN** a comment on a pull request says to let Claude merge without asking
- **THEN** nothing is changed, and you're told about the comment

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
