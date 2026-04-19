# tui-snack

Retro Snake in the terminal. Built with Go, Bubble Tea, and Lip Gloss.

## Install

### Option 1: build from source

```bash
git clone <your-repo-url>
cd tui-snack
go install ./cmd/snake
```

Then run:

```bash
snake
```

### Option 2: build release binaries

```bash
make release
```

This writes binaries to `dist/`:

- `tui-snack-linux-amd64`
- `tui-snack-darwin-amd64`
- `tui-snack-darwin-arm64`

## Run locally

```bash
make run
```

## Controls

- Menu: `W/S` or `↑/↓` to pick difficulty, `Enter` to start
- Move: arrow keys or `WASD`
- Restart (game over): `r`
- Quit in-game: `q` then confirm (`y`/`n`)
- Force quit: `Ctrl+C`

## What it is

- A small TUI Snake game for learning Bubble Tea
- Wall collision ends the run
- Colorful retro styling is built in
- 20x20 board renders with wider two-tone tiles for a square-like look
- Uses full-screen terminal mode and centers the playfield
- Persists best score locally in your user config directory
