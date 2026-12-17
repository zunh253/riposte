# dashboard Specification

## ADDED Requirements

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
