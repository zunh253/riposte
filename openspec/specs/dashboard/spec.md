# dashboard Specification

## Purpose

Show everything you need at a glance and make every action one key, click or tap away, from a wide screen to a phone.

## Requirements

### Requirement: Opening fast
The dashboard SHALL show the last known list at once with its age, and replace it when fresh data arrives.

#### Scenario: Morning
- **WHEN** you open the dashboard for the first time that day
- **THEN** yesterday's list appears immediately, marked with its time, and is updated in place

### Requirement: Staying fresh
The dashboard SHALL refresh at least every minute while it has focus and every five minutes otherwise. Regular refreshing SHALL use less than 500 of GitHub's hourly points. It SHALL show how old the data is.

#### Scenario: Coming back
- **WHEN** you return to the dashboard after half an hour in another tab
- **THEN** it refreshes right away

#### Scenario: Offline
- **WHEN** GitHub can't be reached
- **THEN** the last list stays, and the header says since when it's offline

### Requirement: One team at a time
You SHALL be able to limit the dashboard to one team and back to all, by going to the next or previous one or straight to one by its number. Each team SHALL show how many pull requests need you there, also while another team is selected.

#### Scenario: Focus on one team
- **WHEN** you choose team API
- **THEN** only its pull requests are shown, and the other teams keep their counts

#### Scenario: One after the other
- **WHEN** you go to the next team from the last one
- **THEN** all teams are shown again

### Requirement: Any size
The dashboard SHALL adapt while running to any size from 38 columns and 16 rows. It SHALL always show what each pull request waits for in full.

#### Scenario: From desk to phone
- **WHEN** you open the running dashboard on a phone
- **THEN** it changes to one column and keeps the selection

#### Scenario: Too small
- **WHEN** the terminal is smaller than that
- **THEN** it asks for more room, and returns as it was when there is

### Requirement: Keys, clicks and taps
Every action SHALL be possible with the keyboard alone and with clicks or taps alone, without hovering, dragging, long presses or modifier keys.

#### Scenario: Phone without a keyboard
- **WHEN** you use only taps in a window of 42 columns
- **THEN** you can open a pull request, start a session, give the go-ahead, send it back and return

### Requirement: No accidents
The go-ahead and stopping SHALL ask for confirmation. The main button's key SHALL never give the go-ahead. The selection SHALL stay on the same pull request when the order changes.

#### Scenario: List changes under your finger
- **WHEN** a new pull request appears on top just as you press a key
- **THEN** the key acts on the pull request that was selected

#### Scenario: Buttons move under your finger
- **WHEN** something on the screen changes by itself less than half a second before you tap
- **THEN** the tap is for what was there before

#### Scenario: Double tap
- **WHEN** you tap "go ahead" twice in a row at the same place
- **THEN** you're asked for confirmation, and nothing is confirmed

### Requirement: Nothing you didn't mean
Keys SHALL act only on what's on the screen. A dialog SHALL stay until you close it, also when there's nothing left to decide, and then say so. A key that can't do anything for the selected pull request SHALL say why.

#### Scenario: Writing while things change
- **WHEN** the hold ends while you write what Claude should wait for
- **THEN** the rest of your sentence stays text, nothing is sent, and the dialog says that Claude doesn't wait any more

#### Scenario: Nothing selected
- **WHEN** you press a key while the chosen team has no pull requests
- **THEN** nothing happens to the pull requests of other teams

### Requirement: Finishing what was asked
Whatever you asked for SHALL be finished even if you quit the dashboard meanwhile.

#### Scenario: Quitting right after starting
- **WHEN** you start a session and quit at once
- **THEN** the dashboard closes when the session has started

### Requirement: Meaning without colour
Every status SHALL be clear from words alone, with colours and emojis switched off. The dashboard SHALL respect the request for no colour and fit both light and dark terminals.

#### Scenario: No colour
- **WHEN** colours are switched off in the terminal's environment
- **THEN** nothing is lost except the colour

### Requirement: The same list as text
`list` SHALL print the same pull requests in the same order as plain sentences, or as JSON for scripts.

#### Scenario: Screen reader
- **WHEN** you run `list`
- **THEN** each pull request is one sentence without decoration

### Requirement: A short "done today"
The dashboard SHALL show the five pull requests that were merged last, and how many more there are today. It SHALL show all of them when you ask for it.

#### Scenario: A busy day
- **WHEN** 33 pull requests were merged today
- **THEN** you see the newest five and that there are 28 more, and one key or tap shows them

### Requirement: Looking back at what's done
You SHALL be able to select what was merged today like any other pull request, see when and by whom it was merged, what it took and its history, and open it in the browser. The dashboard SHALL NOT offer anything that needs an open pull request, and SHALL NOT select a merged one by itself. The one you selected SHALL stay in the list, also when newer ones follow.

#### Scenario: What happened there
- **WHEN** you go down from the last open pull request
- **THEN** the one that was merged last is selected, and you see its history, including what Claude did

#### Scenario: Too late
- **WHEN** you press the key for the go-ahead on a merged pull request
- **THEN** the dashboard says that it's merged already

#### Scenario: Merged while it's selected
- **WHEN** the selected pull request is merged
- **THEN** the next open one is selected

#### Scenario: Others follow
- **WHEN** you look at the fifth one that's done, and another pull request is merged
- **THEN** yours is still selected and in the list

#### Scenario: On a phone
- **WHEN** you tap one that's done
- **THEN** its details fill the screen, with a way to the browser and a way back
