# Spec Delta

## ADDED Requirements

### Requirement: Leaving the dashboard and coming back
Without Rex, going to a session SHALL pause the dashboard, and leaving the session SHALL bring it back.

#### Scenario: There and back
- **WHEN** you go to a session from the dashboard in another terminal than Rex and leave it again
- **THEN** the dashboard is back, with the same pull request selected

### Requirement: Links on the device in use
Links SHALL open on the device that shows the dashboard. If that device doesn't allow it, the system SHALL say so instead of opening the page elsewhere.

#### Scenario: On the phone
- **WHEN** you tap a pull request's link in the phone app
- **THEN** it opens on the phone

#### Scenario: A phone that doesn't allow it
- **WHEN** you press "Browser" on a phone without Remote Control
- **THEN** nothing opens on your computer, and you're told to tap the link

### Requirement: From any tab
In Rex, the system SHALL offer a shortcut that lists what needs you in Rex's command palette and goes to the chosen one. It SHALL work while the dashboard is closed. The system SHALL NOT change Rex's configuration by itself.

#### Scenario: Shortcut
- **WHEN** you press the shortcut in any tab and choose a pull request
- **THEN** you arrive at its session, or its page if it has none
