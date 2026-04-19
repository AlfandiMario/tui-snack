# Engineering Plan: Retro Snake TUI (Implemented)

## Problem and Approach
Build a simple terminal Snake game as a learning project for TUI programming, optimized for finishing a playable result quickly.

The chosen stack is **Go + Bubble Tea** for the app loop, plus **Lip Gloss** for colorful rendering.

## Current Project State
- Project root: `/home/mario/Learning/tui-snack`
- Implemented files:
  - `go.mod`, `go.sum`
  - `cmd/snake/main.go`
  - `internal/snake/model.go`
  - `internal/snake/update.go`
  - `internal/snake/view.go`
  - `internal/snake/logic_test.go`

## Tech Stack
- Language: Go
- TUI framework: `github.com/charmbracelet/bubbletea`
- Styling: `github.com/charmbracelet/lipgloss`
- Stdlib: `time`, `math/rand`

## MVP Scope
1. Single-player Snake in terminal.
2. Fixed board (20x20 default).
3. Controls: arrow keys + WASD.
4. Food spawn and snake growth.
5. Collision rules: wall and self collision end game.
6. Score display and controls for restart (`r`) / quit (`q`, `ctrl+c`).

## Phase-2 Scope (Colorful)
1. Colorized snake head/body/food/walls.
2. Distinct game-over and HUD styles.
3. Adaptive colors for better dark/light terminal readability.
4. Keep gameplay logic unchanged (visual layer only).

## Planned Structure
```text
tui-snack/
  go.mod
  cmd/snake/main.go
  internal/snake/model.go
  internal/snake/update.go
  internal/snake/view.go
  internal/snake/logic_test.go
```

## Implementation Steps (Completed)
1. Initialize module and dependencies.
2. Define core model types (`Point`, `Direction`, `GameState`, `Model`, `Theme`).
3. Implement game logic (`step`, direction guard, collision, food spawn).
4. Wire Bubble Tea loop (`Init`, `Update`, tick command, key handling).
5. Render board/HUD/game-over view.
6. Add focused logic tests.
7. Apply colorful Phase-2 styling.

## Key Decisions
- Keep architecture intentionally small and easy to read.
- Keep game loop message-driven with Bubble Tea ticks.
- Prevent immediate reverse direction (e.g., Right -> Left).
- Separate concerns by file (`model`, `update`, `view`, `tests`).

## Risks and Mitigations
- Input complexity in TUI: centralized key mapping in `Update`.
- Game-rule bugs: pure helper functions + focused tests.
- Scope creep: MVP first, then color layer.

## Status
- MVP: complete
- Phase-2 colorful upgrade: complete
