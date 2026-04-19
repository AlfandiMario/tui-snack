# How It Works: Snake TUI (Developer Catch-up)

This guide helps you quickly understand the current codebase and where to change things.

## 1. Entry Point and Runtime

File: `cmd/snake/main.go`

- Creates a model with defaults:
  - width: `20`
  - height: `20`
  - tick rate: `120ms`
  - seed: `time.Now().UnixNano()`
- Starts Bubble Tea with `tea.NewProgram(model).Run()`.

So the app lifecycle is controlled by Bubble Tea, and your game logic lives in the model methods.

## 2. Code Layout by Responsibility

### `internal/snake/model.go`
- Defines core types:
  - `GameState` (`StateRunning`, `StateGameOver`)
  - `Direction` (`Up`, `Down`, `Left`, `Right`)
  - `Point` (`X`, `Y`)
  - `Theme` (Lip Gloss styles)
  - `Model` (all game state)
- `NewModel(...)` validates defaults, seeds RNG, loads theme, and calls `reset()`.
- `reset()` initializes snake position, direction, score, state, and first food.

### `internal/snake/update.go`
- Owns the game loop behavior and rule updates.
- `tickCmd(...)` schedules periodic `tickMsg` messages.
- `Update(msg tea.Msg)` handles:
  - key input (`q`, `ctrl+c`, `r`, arrows/WASD)
  - tick messages (advance game when running)
- `step()` executes one game tick:
  1. compute next head
  2. check wall collision
  3. check self collision
  4. move snake
  5. if food eaten: grow, increment score, respawn food
- Helper functions keep logic testable:
  - `setDirection`, `stepPoint`, `isOpposite`
  - `moveSnake`, `willCollideWithSnake`, `randomEmptyPoint`

### `internal/snake/view.go`
- Builds and returns the full terminal frame string.
- Renders:
  - title + HUD line
  - bordered board
  - snake head/body, food, and empty cells
  - game-over and error text when relevant
- Uses Lip Gloss styles from `Model.theme` for color.

### `internal/snake/logic_test.go`
- Focused behavior tests for core logic:
  - opposite-direction checks
  - movement with/without growth
  - tail collision edge case
  - food spawn validity
  - wall collision game-over
  - score/length increase after eating food

## 3. Data Model You Should Know

`Model` is the single source of truth:

- Board: `width`, `height`
- Timing: `tickRate`
- Snake: `snake []Point` (index `0` is head)
- Direction: `dir`
- Food: `food`
- Progress: `score`, `state`, `err`
- Runtime support: `rng`, `theme`

If behavior looks wrong, inspect these fields first.

## 4. Runtime Flow (What Happens Each Frame)

1. `Init()` returns first `tickCmd`.
2. Bubble Tea sends input and tick messages to `Update()`.
3. On tick:
   - if running, `step()` mutates game state
   - schedules next tick while still running
4. Bubble Tea calls `View()` to repaint terminal from current model state.

Important: this is a message-driven loop; there is no manual infinite loop in your code.

## 5. Game Rules in Current Implementation

- Wall hit => `StateGameOver`
- Self hit => `StateGameOver`
- Reverse direction in one move is blocked
- Eating food:
  - snake grows by one
  - score increments
  - new food spawns on an empty cell
- Press `r` only works when game is over (resets game)

## 6. Color System (Phase-2)

Color definitions are centralized in `defaultTheme()` in `model.go`.

Styles include:
- `Title`, `HUD`
- `Wall`
- `Head`, `Body`
- `Food`
- `Empty`
- `GameOver`, `Error`

They use `lipgloss.AdaptiveColor` for dark/light terminal fallback behavior.

## 7. Run, Test, Build

From project root:

```bash
go run ./cmd/snake
go test ./...
go build ./...
```

## 8. Common Changes and Where to Edit

| Change | File |
|---|---|
| Board size / speed defaults | `cmd/snake/main.go` |
| Initial snake setup / theme | `internal/snake/model.go` |
| Input keys / movement rules | `internal/snake/update.go` |
| Visual characters / board output | `internal/snake/view.go` |
| Game rule regression checks | `internal/snake/logic_test.go` |

## 9. Safe Next Enhancements

Good incremental improvements:
- Difficulty levels (multiple tick rates)
- Best-score persistence to local file
- Pause/resume key
- Start/menu screen
- Optional wall-wrap mode

Keep updates separated by responsibility (`update` for behavior, `view` for rendering) to preserve readability.
