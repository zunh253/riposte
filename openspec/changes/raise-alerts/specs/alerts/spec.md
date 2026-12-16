# Spec Delta

## Purpose

Tell you that it's your move while you're busy with something else, without becoming noise.

## ADDED Requirements

### Requirement: Only your move
The system SHALL alert only when a pull request becomes your move, or when one was merged or approved. Progress and other people's moves SHALL be silent.

#### Scenario: Claude starts fixing
- **WHEN** Claude starts working on comments
- **THEN** there's no alert

#### Scenario: Ready
- **WHEN** Claude holds for your final touch
- **THEN** you're alerted with the pull request and "ready to merge"

### Requirement: Once per reason
The system SHALL alert once for each reason and pull request, also after a restart. If the reason goes away and comes back, it SHALL alert again.

#### Scenario: Restart
- **WHEN** you restart the dashboard while three pull requests are your move
- **THEN** there's no new alert for them

### Requirement: A mark on the tab
The system SHALL mark its own terminal tab while something waits for you, with the number, where the terminal supports it. The mark SHALL disappear when nothing waits any more or the dashboard closes.

#### Scenario: Last one done
- **WHEN** you deal with the last of your moves
- **THEN** the mark disappears

### Requirement: Never twice
When the terminal announces status reports itself, the system SHALL NOT send its own notification or sound for the same thing.

#### Scenario: In Rex
- **WHEN** it becomes your move and Rex notifies you about it
- **THEN** there's exactly one notification

### Requirement: Quiet when you want it
Notifications and sounds SHALL each have a switch, and SHALL stay silent during quiet hours. What happened meanwhile SHALL be announced as one alert afterwards, if it still waits for you.

#### Scenario: After the night
- **WHEN** four pull requests became your move during quiet hours and three still are
- **THEN** you get one alert that says that 3 need you

### Requirement: Nothing while you're looking
The system SHALL NOT notify or play the sound for your move while the dashboard has focus.

#### Scenario: Looking at it
- **WHEN** the dashboard has focus and a pull request becomes your move
- **THEN** only the screen shows it
