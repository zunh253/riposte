# Proposal

## Why

"Add this repo to Riposte" is something you'd say to Claude while you're working in that repo. Claude can edit the file, but it doesn't know where it is, which settings exist, or how to check the result. So it guesses, and a guessed setting or folder only shows later.

## What Changes

- A third skill, `/riposte`, changes and explains the configuration.
- Three commands that the skill needs and people can use as well: they explain every setting, say where the file is, and check it.
- You can always see for which teams Claude finishes without asking.

## Capabilities

### New Capabilities

### Modified Capabilities

- `skills`: one more skill, and what it may change
- `configuration`: explaining and checking it from the command line, and showing who finishes by itself

## Impact

`skills install` and `setup` offer one skill more. The dashboard works without it, so `doctor` only gives a hint when it's missing.
