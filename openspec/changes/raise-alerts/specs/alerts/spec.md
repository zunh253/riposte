# Spec Delta

## Purpose

Tell you that something needs you while you're busy with something else, without becoming noise.

## ADDED Requirements

### Requirement: Only when it needs you
The system SHALL alert only when a pull request starts to need you, when it becomes overdue, or when one was merged or approved. Progress and waiting SHALL be silent.

#### Scenario: Claude starts fixing
- **WHEN** Claude starts working on comments
- **THEN** there's no alert

#### Scenario: Ready
- **WHEN** Claude holds for your go-ahead
- **THEN** you're alerted with the pull request and "ready to merge"

### Requirement: Every pull request in your list
The system SHALL alert for every pull request in your list and for every reason that makes it need you, whether or not a Claude session works on it. What the dashboard shows or hides at that moment SHALL make no difference.

#### Scenario: No session
- **WHEN** Mina requests your review on a pull request that no session has ever worked on
- **THEN** you're alerted with the pull request and "Mina asked for your review"

#### Scenario: Hidden by a filter
- **WHEN** the dashboard shows only the team WEB and a pull request of the team API starts to need you
- **THEN** you're alerted

### Requirement: One reminder
When something that needs you becomes overdue, the system SHALL remind you once.

#### Scenario: Forgotten review
- **WHEN** your review was requested eight working hours ago and you haven't reacted
- **THEN** you get one reminder that says how long it has waited, and no further ones

### Requirement: While the dashboard is closed
The system SHALL offer to check for you every five minutes while the dashboard is closed. It SHALL do so only after you agreed, and SHALL be possible to switch off with one command. It SHALL NOT announce anything that an open dashboard announces.

#### Scenario: Not asked for
- **WHEN** you never agreed to it
- **THEN** nothing of Riposte runs while it's closed, apart from what a Claude session waits for

#### Scenario: Closed over lunch
- **WHEN** you agreed, the dashboard is closed, and CI fails on your pull request
- **THEN** you're alerted within six minutes

#### Scenario: Opened later
- **WHEN** you open the dashboard after such an alert
- **THEN** it isn't announced a second time

### Requirement: Once per reason
The system SHALL alert once for each reason and pull request, also after a restart. If the reason goes away and comes back, it SHALL alert again.

#### Scenario: Restart
- **WHEN** you restart the dashboard while three pull requests need you
- **THEN** there's no new alert for them

### Requirement: A mark on the tab
The system SHALL mark its own terminal tab while something waits for you, with the number, where the terminal supports it. The mark SHALL disappear when nothing waits any more or the dashboard closes.

#### Scenario: Last one done
- **WHEN** you deal with the last one that needs you
- **THEN** the mark disappears

### Requirement: Never twice
When the terminal announces status reports itself, the system SHALL NOT send its own notification or sound for the same thing.

#### Scenario: In Rex
- **WHEN** a pull request needs you and Rex notifies you about it
- **THEN** there's exactly one notification

### Requirement: Quiet when you want it
Notifications and sounds SHALL each have a switch, and SHALL stay silent during quiet hours. What happened meanwhile SHALL be announced as one alert afterwards, if it still waits for you.

#### Scenario: After the night
- **WHEN** four pull requests started to need you during quiet hours and three still do
- **THEN** you get one alert that says that 3 need you

### Requirement: Nothing while you're looking
The system SHALL NOT notify or play the "needs you" sound while the dashboard has focus.

#### Scenario: Looking at it
- **WHEN** the dashboard has focus and a pull request starts to need you
- **THEN** only the screen shows it
