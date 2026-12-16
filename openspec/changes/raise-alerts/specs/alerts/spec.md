# Spec Delta

## Purpose

Tell you that something needs you while you're busy with something else, without becoming noise.

## ADDED Requirements

### Requirement: Only when it needs you
The system SHALL alert only when a pull request starts to need you, or when one was merged or approved. Progress and waiting SHALL be silent.

#### Scenario: Claude starts fixing
- **WHEN** Claude starts working on comments
- **THEN** there's no alert

#### Scenario: Ready
- **WHEN** Claude holds for your go-ahead
- **THEN** you're alerted with the pull request and "ready to merge"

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
