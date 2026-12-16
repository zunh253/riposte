# weekly-numbers Specification

## Purpose

Show how your pull requests and reviews went in a week, and whether things are getting better.

## Requirements

### Requirement: The numbers
For a week from Monday to Sunday, the system SHALL show: your pull requests merged, in total and per team; the median time from ready to merged; the median wait for the first review; the median number of rounds until the merge; reviews you gave; your median response time; and what's stuck.

#### Scenario: Draft time
- **WHEN** a pull request was a draft for three days before it was ready
- **THEN** the time until the merge starts when it became ready

#### Scenario: Bot review
- **WHEN** a bot reviews within a minute and Mina after five hours
- **THEN** the wait for the first review is five hours

#### Scenario: Nothing to count
- **WHEN** nothing was merged in a week
- **THEN** it shows 0 merged, and no time instead of a time of zero

### Requirement: Working time
All times SHALL count your configured working hours only. Time in which a pull request was a draft or closed SHALL NOT count.

#### Scenario: Over the weekend
- **WHEN** work ends at 17:00 and starts at 09:00, and a pull request that's ready on Friday at 16:00 is merged on Monday at 10:00
- **THEN** it took two hours

#### Scenario: Closed and reopened
- **WHEN** a pull request was closed for two days and then reopened and merged
- **THEN** those two days aren't in its time

### Requirement: Which week
A pull request SHALL belong to the week in which it was merged. A wait or a response SHALL belong to the week in which it ended.

#### Scenario: From one week to the next
- **WHEN** a pull request was opened in week 50 and merged in week 51
- **THEN** it counts for week 51 only

#### Scenario: Given up
- **WHEN** a pull request was closed without a merge
- **THEN** it isn't among the merged ones, and has no time until the merge

### Requirement: Rounds and reviews
A round SHALL be when others raised points and the author did something about them. Reviews by the same person that follow each other within minutes SHALL count as one. A response SHALL count only if you were asked by name.

#### Scenario: Remarks by a bot
- **WHEN** a bot leaves points and the author pushes a fix
- **THEN** that's a round

#### Scenario: Your team was asked
- **WHEN** a review was requested from a team that you're in, and you give it
- **THEN** it counts as a review you gave, but not for your response time

### Requirement: Claude's share
The system SHALL show how many rounds and reviews happened while a Claude session was on the pull request, and how often it needed you: questions and go-aheads.

#### Scenario: Before Riposte
- **WHEN** you look at a week from before Riposte was installed
- **THEN** this part says that there's no data for it

### Requirement: Trends in words
Each number SHALL show the last eight weeks and say in a word whether it got better, worse or stayed the same, compared with the median of the weeks before. A difference of less than a fifth SHALL count as the same. With fewer than three pull requests in a week, it SHALL leave the word out.

#### Scenario: Quiet week
- **WHEN** only one pull request was merged this week
- **THEN** its time is shown without saying better or worse

#### Scenario: A week that isn't over
- **WHEN** it's Wednesday
- **THEN** the counts of this week say "so far" instead of being compared with full weeks

### Requirement: Stuck
A pull request SHALL count as stuck when the same person or thing has been waited for longer than two working days. The system SHALL say who or what that is, and for how long. Drafts and pull requests that Claude works on SHALL NOT count.

#### Scenario: Waiting for a review
- **WHEN** Aiko's review has been requested for three working days
- **THEN** the pull request is listed as stuck, waiting for Aiko

#### Scenario: Another week
- **WHEN** you look at an earlier week
- **THEN** nothing is listed as stuck, because that's only known for now

### Requirement: Moving between weeks
The system SHALL let you go back 44 weeks, and not into the future.

#### Scenario: The week before
- **WHEN** you press `←` in week 51
- **THEN** week 50 appears with its own eight weeks of trend

### Requirement: Reading the past
The past SHALL come from GitHub, so that trends are there from the first day. What's known SHALL be shown at once while the rest is read, and nothing SHALL be shown as a number while it would be wrong. Below 1,000 remaining GitHub requests, the system SHALL wait with reading the past.

#### Scenario: The first time
- **WHEN** you open the week for the first time
- **THEN** the screen says that the past is being read and how long that takes

#### Scenario: Offline
- **WHEN** GitHub can't be reached and the numbers are from an hour ago
- **THEN** they're shown, with a note that the newest changes are missing

### Requirement: No comparing people
The system SHALL NOT show numbers about other people or rank them.

#### Scenario: Any week
- **WHEN** you look at the week
- **THEN** other people appear only as the one a pull request waits for
