package snake

import (
	"math/rand"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func TestRenderedBoardDimensions(t *testing.T) {
	t.Parallel()

	if got := renderedBoardInnerWidth(20); got != 40 {
		t.Fatalf("expected rendered inner width 40, got %d", got)
	}
	if got := renderedBoardOuterWidth(20); got != 42 {
		t.Fatalf("expected rendered outer width 42, got %d", got)
	}
	if got := renderedBoardInnerHeight(20); got != 20 {
		t.Fatalf("expected rendered inner height 20, got %d", got)
	}
	if got := renderedBoardOuterHeight(20); got != 22 {
		t.Fatalf("expected rendered outer height 22, got %d", got)
	}
}

func TestIsOpposite(t *testing.T) {
	t.Parallel()

	if !isOpposite(Up, Down) {
		t.Fatalf("expected up and down to be opposites")
	}
	if !isOpposite(Left, Right) {
		t.Fatalf("expected left and right to be opposites")
	}
	if isOpposite(Up, Left) {
		t.Fatalf("expected up and left not to be opposites")
	}
}

func TestMoveSnakeNoGrowth(t *testing.T) {
	t.Parallel()

	snake := []Point{{X: 3, Y: 2}, {X: 2, Y: 2}, {X: 1, Y: 2}}
	moved := moveSnake(snake, Point{X: 4, Y: 2}, false)

	want := []Point{{X: 4, Y: 2}, {X: 3, Y: 2}, {X: 2, Y: 2}}
	for i := range want {
		if moved[i] != want[i] {
			t.Fatalf("segment %d mismatch: got %+v want %+v", i, moved[i], want[i])
		}
	}
}

func TestMoveSnakeGrowth(t *testing.T) {
	t.Parallel()

	snake := []Point{{X: 3, Y: 2}, {X: 2, Y: 2}, {X: 1, Y: 2}}
	moved := moveSnake(snake, Point{X: 4, Y: 2}, true)

	if len(moved) != 4 {
		t.Fatalf("expected snake length 4, got %d", len(moved))
	}
	if moved[0] != (Point{X: 4, Y: 2}) {
		t.Fatalf("unexpected head position: %+v", moved[0])
	}
}

func TestWillCollideWithSnakeAllowsTailCellWhenNotGrowing(t *testing.T) {
	t.Parallel()

	snake := []Point{{X: 2, Y: 2}, {X: 2, Y: 3}, {X: 1, Y: 3}}
	tail := Point{X: 1, Y: 3}

	if willCollideWithSnake(tail, snake, false) {
		t.Fatalf("expected moving into tail cell to be allowed when not growing")
	}
	if !willCollideWithSnake(tail, snake, true) {
		t.Fatalf("expected moving into tail cell to collide when growing")
	}
}

func TestRandomEmptyPoint(t *testing.T) {
	t.Parallel()

	rng := rand.New(rand.NewSource(7))
	snake := []Point{
		{X: 0, Y: 0},
		{X: 1, Y: 0},
		{X: 0, Y: 1},
	}

	p, err := randomEmptyPoint(2, 2, snake, rng)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p != (Point{X: 1, Y: 1}) {
		t.Fatalf("unexpected free point: %+v", p)
	}
}

func TestStepWallCollisionEndsGame(t *testing.T) {
	t.Parallel()

	m := Model{
		width:    5,
		height:   5,
		tickRate: 100 * time.Millisecond,
		snake:    []Point{{X: 4, Y: 2}, {X: 3, Y: 2}, {X: 2, Y: 2}},
		dir:      Right,
		state:    StateRunning,
		rng:      rand.New(rand.NewSource(1)),
		theme:    defaultTheme(),
	}

	if err := m.step(); err != nil {
		t.Fatalf("step returned unexpected error: %v", err)
	}
	if m.state != StateGameOver {
		t.Fatalf("expected game over state after wall collision")
	}
}

func TestStepGrowthIncreasesScore(t *testing.T) {
	t.Parallel()

	m := Model{
		width:    6,
		height:   6,
		tickRate: 100 * time.Millisecond,
		snake:    []Point{{X: 2, Y: 2}, {X: 1, Y: 2}, {X: 0, Y: 2}},
		dir:      Right,
		food:     Point{X: 3, Y: 2},
		state:    StateRunning,
		rng:      rand.New(rand.NewSource(2)),
		theme:    defaultTheme(),
	}

	if err := m.step(); err != nil {
		t.Fatalf("step returned unexpected error: %v", err)
	}
	if m.score != 1 {
		t.Fatalf("expected score 1 after eating food, got %d", m.score)
	}
	if len(m.snake) != 4 {
		t.Fatalf("expected snake length 4 after growth, got %d", len(m.snake))
	}
}

func TestNewModelStartsInMenu(t *testing.T) {
	t.Parallel()

	m := NewModel(20, 20, 120*time.Millisecond, 1)
	if m.state != StateMenu {
		t.Fatalf("expected initial state to be menu, got %v", m.state)
	}
}

func TestMenuStartBeginsCountdown(t *testing.T) {
	t.Parallel()

	m := NewModel(20, 20, 120*time.Millisecond, 1)
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	updated, ok := next.(Model)
	if !ok {
		t.Fatalf("expected updated model type")
	}
	if updated.state != StateCountdown {
		t.Fatalf("expected countdown state, got %v", updated.state)
	}
	if updated.countdown != 3 {
		t.Fatalf("expected countdown value 3, got %d", updated.countdown)
	}
}

func TestCountdownTransitionsToRunning(t *testing.T) {
	t.Parallel()

	m := NewModel(20, 20, 120*time.Millisecond, 1)
	started, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model := started.(Model)
	if model.state != StateCountdown {
		t.Fatalf("expected countdown state")
	}

	modelAny, _ := model.Update(tickMsg(time.Now()))
	model = modelAny.(Model)
	if model.countdown != 2 {
		t.Fatalf("expected countdown 2, got %d", model.countdown)
	}

	modelAny, _ = model.Update(tickMsg(time.Now()))
	model = modelAny.(Model)
	if model.countdown != 1 {
		t.Fatalf("expected countdown 1, got %d", model.countdown)
	}

	modelAny, _ = model.Update(tickMsg(time.Now()))
	model = modelAny.(Model)
	if model.state != StateRunning {
		t.Fatalf("expected running state after countdown, got %v", model.state)
	}
}

func TestRunningQuitRequiresConfirmation(t *testing.T) {
	t.Parallel()

	m := NewModel(20, 20, 120*time.Millisecond, 1)
	m.state = StateRunning

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	updated := next.(Model)
	if updated.state != StateConfirmQuit {
		t.Fatalf("expected confirm quit state, got %v", updated.state)
	}
}

func TestQuitConfirmationCancelReturnsToRunning(t *testing.T) {
	t.Parallel()

	m := NewModel(20, 20, 120*time.Millisecond, 1)
	m.state = StateConfirmQuit
	m.confirmQuitFrom = StateRunning

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	updated := next.(Model)
	if updated.state != StateRunning {
		t.Fatalf("expected return to running state, got %v", updated.state)
	}
}

func TestPauseResumeToggle(t *testing.T) {
	t.Parallel()

	m := NewModel(20, 20, 120*time.Millisecond, 1)
	m.state = StateRunning

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
	paused := next.(Model)
	if paused.state != StatePaused {
		t.Fatalf("expected paused state, got %v", paused.state)
	}

	next, _ = paused.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
	resumed := next.(Model)
	if resumed.state != StateRunning {
		t.Fatalf("expected running state after resume, got %v", resumed.state)
	}
}

func TestPauseQuitConfirmationCancelReturnsToPaused(t *testing.T) {
	t.Parallel()

	m := NewModel(20, 20, 120*time.Millisecond, 1)
	m.state = StatePaused

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	confirm := next.(Model)
	if confirm.state != StateConfirmQuit {
		t.Fatalf("expected confirm quit state, got %v", confirm.state)
	}

	next, _ = confirm.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	back := next.(Model)
	if back.state != StatePaused {
		t.Fatalf("expected paused state after cancel, got %v", back.state)
	}
}

func TestBestScoreIsUpdatedAndPersisted(t *testing.T) {
	t.Parallel()

	scorePath := filepath.Join(t.TempDir(), "highscore.json")
	m := Model{
		width:         6,
		height:        6,
		tickRate:      100 * time.Millisecond,
		snake:         []Point{{X: 2, Y: 2}, {X: 1, Y: 2}, {X: 0, Y: 2}},
		dir:           Right,
		food:          Point{X: 3, Y: 2},
		state:         StateRunning,
		rng:           rand.New(rand.NewSource(2)),
		theme:         defaultTheme(),
		scoreFilePath: scorePath,
	}

	if err := m.step(); err != nil {
		t.Fatalf("step returned unexpected error: %v", err)
	}
	if m.bestScore != 1 {
		t.Fatalf("expected best score 1, got %d", m.bestScore)
	}

	best, err := loadBestScore(scorePath)
	if err != nil {
		t.Fatalf("failed to load persisted score: %v", err)
	}
	if best != 1 {
		t.Fatalf("expected persisted score 1, got %d", best)
	}
}

func TestWindowResizeUpdatesTerminalSize(t *testing.T) {
	t.Parallel()

	m := NewModel(20, 20, 120*time.Millisecond, 1)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	updated := next.(Model)
	if updated.termW != 120 || updated.termH != 40 {
		t.Fatalf("expected terminal size 120x40, got %dx%d", updated.termW, updated.termH)
	}
}

func TestViewTerminalTooSmallFallback(t *testing.T) {
	t.Parallel()

	m := NewModel(20, 20, 120*time.Millisecond, 1)
	m.state = StateRunning
	m.termW = 24
	m.termH = 10

	view := m.View()
	if !strings.Contains(view, "Terminal too small") {
		t.Fatalf("expected terminal-too-small message, got view:\n%s", view)
	}
}
