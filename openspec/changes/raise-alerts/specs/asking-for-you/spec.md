# Spec Delta

## Purpose

Let a Claude session hand a decision to you instead of guessing, without waiting for you to look at its tab.

## ADDED Requirements

### Requirement: Asking with a reason
`ask` SHALL make a pull request need you and show the given question as its sentence. It SHALL return at once, and SHALL refuse an empty question. The question SHALL be cleaned like other people's text and shortened where it doesn't fit.

#### Scenario: A decision that isn't Claude's
- **WHEN** Claude asks "Mina wants the old name back, Jonas the new one. Which one?"
- **THEN** the pull request needs you, shows that question, and you're alerted with it

#### Scenario: Asked twice
- **WHEN** Claude asks a second question about the same pull request before you answered the first
- **THEN** the second replaces the first, and you're alerted again

### Requirement: Until it's answered
A question SHALL stay open until the session goes on working on the pull request, until you dismiss it, or until the pull request is merged or closed. It SHALL stay open when the session ends.

#### Scenario: Answered in the session
- **WHEN** you answer Claude and it continues with the pull request
- **THEN** the question disappears by itself

#### Scenario: Tab closed
- **WHEN** you close Claude's tab without answering
- **THEN** the pull request still needs you with the same question
