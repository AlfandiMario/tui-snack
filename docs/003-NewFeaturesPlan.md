# PLAN: Snake TUI Feature Expansion

## Overview
Expand the current Snake TUI into a fuller retro game without turning it into a large framework project. Keep the codebase simple, state-driven, and reviewable by shipping one feature per commit.

Public releases should be built from Git tags using GitHub Actions, producing Linux and macOS binaries as release assets.

## Release Binary Strategy

Use a tag-triggered GitHub Actions workflow:

- Trigger on `push` for tags like `v*`
- Build a small matrix:
  - `linux/amd64`
  - `darwin/amd64`
  - `darwin/arm64`
- Build with:
  - `CGO_ENABLED=0`
  - `go build -trimpath -ldflags "-s -w"`
- Upload the binaries to the GitHub Release

Recommended release flow:
1. Merge feature commits.
2. Tag the release commit, e.g. `v0.3.0`.
3. Let GitHub Actions build and attach binaries.
4. Publish release notes from the tag.

## Scope

### In scope
- Difficulty selection before game start
- 3-second countdown before the first move
- Confirm modal when pressing `q` in-game
- Pause / resume key
- Best score persistence in a local file
- Full-screen terminal layout with centered board like Bastet

### Out of scope
- Multiplayer
- Online scoreboards
- Fancy animations beyond small state transitions
- New game modes beyond the listed difficulty levels

## Architecture Changes

Keep the current single-model Bubble Tea architecture. Extend the model with explicit states instead of adding new subsystems.

Likely additions:
- `internal/snake/persistence.go` for best-score load/save
- `internal/snake/layout.go` for terminal centering calculations
- Small state fields in `Model` for menu, countdown, pause, and quit confirmation

Do not introduce extra services or packages unless a feature forces it.

## Feature Order and Commit Plan

### 1. GitHub release workflow
Commit: `chore(release): add GitHub Actions release binaries`

Why first: it is independent from gameplay and gives you a repeatable public release path.

### 2. Difficulty selection menu
Commit: `feat(snake): add difficulty selection screen`

Behavior:
- Show `Easy`, `Medium`, `Hard`, `Extreme` before the game starts
- Map the choice to tick speed
- Store the selected difficulty in the model state

### 3. Start countdown
Commit: `feat(snake): add 3-second start countdown`

Behavior:
- After difficulty selection, show `3`, `2`, `1`, `GO`
- Do not move the snake until countdown completes

### 4. Quit confirmation modal
Commit: `feat(snake): confirm quit during gameplay`

Behavior:
- When the player presses `q` in-game, show a modal
- Require explicit confirm before exiting
- Cancel returns to the running game

### 5. Pause / resume
Commit: `feat(snake): add pause and resume`

Behavior:
- Toggle with a single key, preferably `p`
- Freeze movement and timer ticks while paused
- Show a paused overlay or banner

### 6. Best score persistence
Commit: `feat(snake): persist best score locally`

Behavior:
- Save best score to a local file under the user config dir
- Load it on startup
- Show it beside the board/HUD
- Update it only when the current run beats it

Recommended storage:
- `os.UserConfigDir()` + `tui-snack/highscore.json`

### 7. Full-screen centered layout
Commit: `feat(snake): center board in full screen`

Behavior:
- Use the terminal full screen / alternate screen
- Center the board both horizontally and vertically
- Keep the board readable on resize
- Match the cozy Bastet-style layout

## Implementation Notes

- Keep the state machine explicit: `menu`, `countdown`, `running`, `paused`, `confirm_quit`, `game_over`
- Keep rendering logic in `View`, not in update code
- Keep persistence isolated so the game can still start even if score load/save fails
- Avoid over-abstracting; one file per responsibility is enough

## Failure Modes

- **Invalid config or score file:** ignore the file and continue with best score = 0
- **Terminal too small:** show a helpful message instead of crashing
- **Quit confirm rejected:** return to current gameplay state
- **Countdown interrupted:** resume from the current feature state only if explicitly allowed; otherwise restart the countdown

## Testing Plan

- Unit test the difficulty-to-speed mapping
- Unit test countdown transitions
- Unit test pause and quit-confirm state transitions
- Unit test best-score load/save
- Unit test layout centering math
- Run `go test ./...` after every feature commit

## Recommended Release Tags

- `v0.3.0` — difficulty + countdown + quit modal
- `v0.4.0` — pause/resume + best score
- `v0.5.0` — fullscreen centered layout

