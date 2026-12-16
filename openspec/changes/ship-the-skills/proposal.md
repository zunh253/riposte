# Proposal

## Why

The skills and the commands they call have to match. Today the skills are edited by hand, without history or tests, and depend on a Python script. Shipping them with the program fixes all three.

## What Changes

- `/attack` and `/defend` live in this repository and are built into the program.
- Both stay on a pull request until it's merged, also when an approval is reset, and report with numbers afterwards.
- `skills install` puts them in place, and never overwrites your own edits without asking.
- The Python script is retired after both give the same answers on real pull requests.

## Capabilities

### New Capabilities

- `skills`: installing the two skills and keeping them in step with the program

### Modified Capabilities

## Impact

Writes to `~/.claude/skills/attack` and `~/.claude/skills/defend`. Sessions that still use the script have to finish first.
