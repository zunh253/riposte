# Proposal

## Why

Riposte has to know which teams, repositories and folders are yours. Writing that by hand is dull and easy to get wrong, and a tool that takes an hour to set up doesn't get used.

## What Changes

- A config file that's pleasant to edit and strict about mistakes.
- `setup`, which finds what it can and asks about the rest.
- `doctor`, which checks that all the parts work together.

## Capabilities

### New Capabilities

- `configuration`: teams, repositories, working hours and preferences in one file
- `setup`: the first run, and checking that everything works

### Modified Capabilities

## Impact

New commands `setup` and `doctor`. Reads folders, Rex sessions and recent pull requests.
