# Spec Delta

## Purpose

Show how your pull requests and reviews went in a week, and whether things are getting better.

## ADDED Requirements

### Requirement: The numbers
For a week from Monday to Sunday, the system SHALL show: pull requests merged, in total and per team; the median time from opening to merging; the median wait for the first review; reviews you gave; your median response time; the median number of rounds until approval; and what's stuck.

#### Scenario: Draft time
- **WHEN** a pull request was a draft for three days before it was ready
- **THEN** the time from opening to merging starts when it became ready

#### Scenario: Bot review
- **WHEN** a bot reviews within a minute and Mina after five hours
- **THEN** the wait for the first review is five hours

### Requirement: Claude's share
The system SHALL show how many rounds Claude handled and how often it needed you.

#### Scenario: Before Riposte
- **WHEN** you look at a week from before Riposte was installed
- **THEN** this part says that there's no data for it

### Requirement: Trends in words
Each number SHALL show the last eight weeks and say in a word whether it got better, worse or stayed the same. With fewer than three pull requests in a week, it SHALL leave the word out.

#### Scenario: Quiet week
- **WHEN** only one pull request was merged this week
- **THEN** its time is shown without saying better or worse

### Requirement: Stuck
A pull request SHALL count as stuck when the same person or thing has been waited for longer than two working days. The system SHALL say who or what that is.

#### Scenario: Waiting for a review
- **WHEN** Aiko's review has been requested for three working days
- **THEN** the pull request is listed as stuck, waiting for Aiko

### Requirement: No comparing people
The system SHALL NOT show numbers about other people or rank them.

#### Scenario: Any week
- **WHEN** you look at the week
- **THEN** other people appear only as the one a pull request waits for
