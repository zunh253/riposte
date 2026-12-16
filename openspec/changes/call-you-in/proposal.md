# Proposal

## Why

Claude should do the work as its skill says, without asking about every step. But some decisions aren't its to make, and today it asks them inside a tab that nobody may be looking at.

## What Changes

- The skills go on by themselves and say exactly when a person is really needed.
- In those cases Claude calls you in with a question, its options and a recommendation, and goes on with everything else.
- The dashboard shows the question on the pull request, and you answer it there or in the session.

## Capabilities

### New Capabilities

- `calling-you-in`: when Claude needs a person, how that becomes visible, and how the answer gets back

### Modified Capabilities

- `skills`: when to go on, and when to call you in

## Impact

New command `ask`. Questions and answers are stored in the database. Both skills change.
