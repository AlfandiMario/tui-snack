package snake

import (
	"math/rand"
	"testing"
	"time"
)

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
