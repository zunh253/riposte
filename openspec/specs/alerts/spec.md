# alerts Specification

## Purpose

Tell you that something needs you while you're busy with something else, without becoming noise.

## Requirements

### Requirement: Three reasons and no more
The system SHALL alert for exactly three things:

- **New:** someone else's pull request appears in your list for the first time.
- **A person is needed:** Claude calls you in, holds for your go-ahead, asks for a permission, or stopped before it was done.
- **Merged:** one of your pull requests, or one that you reviewed, was merged.

Everything else SHALL only change the list.

#### Scenario: New
- **WHEN** Mina requests your review on a pull request that wasn't in your list
- **THEN** you're alerted with its title and Mina's name

#### Scenario: A person is needed
- **WHEN** Claude calls you in with a question
- **THEN** you're alerted with that question

#### Scenario: Merged
- **WHEN** Jonas merges a pull request that you reviewed
- **THEN** you're alerted that it was merged

#### Scenario: Silent
- **WHEN** CI fails, a comment arrives, or the author pushes
- **THEN** the list changes and there's no alert

#### Scenario: Your own new pull request
- **WHEN** you open a pull request yourself
- **THEN** there's no alert

### Requirement: The whole list
Alerts SHALL cover every pull request in your list. What the dashboard shows or hides at that moment SHALL make no difference.

#### Scenario: Hidden by a filter
- **WHEN** the dashboard shows only the team WEB, and Claude calls you in on a pull request of the team API
- **THEN** you're alerted

### Requirement: Once per reason
The system SHALL alert once for each reason and pull request, also after a restart. If the reason goes away and comes back, it SHALL alert again.

#### Scenario: Restart
- **WHEN** you restart the dashboard while two questions from Claude are open
- **THEN** there's no new alert for them

### Requirement: A mark on the tab
The system SHALL mark its own terminal tab while Claude needs you or a new pull request hasn't been looked at, with the number, where the terminal supports it. The mark SHALL disappear when nothing waits any more or the dashboard closes.

#### Scenario: Last one done
- **WHEN** you answer the last question and have looked at every new pull request
- **THEN** the mark disappears

### Requirement: Never twice
When the terminal announces status reports itself, the system SHALL NOT send its own notification or sound for the same thing. While the dashboard is open, Claude's sessions SHALL leave notifying you to the system, unless the configuration asks for both.

#### Scenario: In Rex
- **WHEN** Claude calls you in and Rex notifies you about it
- **THEN** there's exactly one notification

#### Scenario: Two dashboards
- **WHEN** two dashboards are open and a pull request is merged
- **THEN** one of them alerts you

#### Scenario: Claude's own notification
- **WHEN** Claude calls you in while the dashboard is open
- **THEN** Claude doesn't send a notification of its own

### Requirement: Heard where you are
The system SHALL fall back to the terminal's bell when it can't show or play anything where you are.

#### Scenario: Over SSH
- **WHEN** you use the dashboard from another computer and a question arrives while you look at something else
- **THEN** the terminal's bell rings, and nothing is shown on the computer that it runs on

### Requirement: Trying it out
You SHALL be able to try each alert without waiting for a real one.

#### Scenario: How does it sound?
- **WHEN** you try the alert for a merge
- **THEN** it looks and sounds like a real one, and says that it's only a test

### Requirement: Quiet when you want it
Notifications and sounds SHALL each have a switch, and SHALL stay silent during quiet hours. What happened meanwhile SHALL be announced as one alert afterwards, if it still waits for you.

#### Scenario: After the night
- **WHEN** Claude called you in on four pull requests during quiet hours and three questions are still open
- **THEN** you get one alert that says that 3 pull requests need you

### Requirement: Nothing while you're looking
The system SHALL NOT notify or play a sound while the dashboard has focus.

#### Scenario: Looking at it
- **WHEN** the dashboard has focus and Claude calls you in
- **THEN** only the screen shows it
