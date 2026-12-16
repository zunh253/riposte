# pull-request-history Specification

## Purpose

Tell the story of a pull request in a few lines that a person can read: who did what, and when.

## Requirements

### Requirement: A readable timeline
`history` SHALL print one line per event in order of time, with the person's name and the local date and time. It SHALL cover opening, commits, reviews with their verdict and number of comments, replies, review requests, dismissed approvals, drafts, merging and closing.

#### Scenario: Name is known
- **WHEN** a person has a name on GitHub
- **THEN** the line shows the name and the login

#### Scenario: Dismissed approval
- **WHEN** an approval was dismissed by a later push
- **THEN** the history shows that it was an approval, and that it was dismissed

### Requirement: Bursts become one line
Events of the same kind by the same person less than 15 minutes apart SHALL be shown as one line.

#### Scenario: Several replies
- **WHEN** Jonas replies in six threads within five minutes
- **THEN** the history has one line that says he replied six times

### Requirement: Leaving out noise
Comments by bots, empty reviews that only wrap a reply, and the closing that comes with a merge SHALL be left out.

#### Scenario: Merge
- **WHEN** a pull request was merged
- **THEN** the history ends with the merge and has no separate line for closing
