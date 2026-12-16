# skills Specification

## MODIFIED Requirements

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
When `/attack` or `/defend` is missing, `doctor` SHALL report a problem. When only `/riposte` is missing, it SHALL give a hint. It SHALL name missing and outdated skills together.

#### Scenario: Only the helper is missing
- **WHEN** `/attack` and `/defend` are installed and `/riposte` isn't
- **THEN** `doctor` doesn't fail, and names the command that installs it

#### Scenario: Missing and outdated
- **WHEN** `/riposte` is missing and `/attack` is from another version
- **THEN** `doctor` names both
