package snake

import (
	"errors"
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type tickMsg time.Time

func tickCmd(delay time.Duration) tea.Cmd {
	return tea.Tick(delay, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func countdownCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		}
		switch m.state {
		case StateMenu:
			return m.handleMenuKey(msg)
		case StateCountdown:
			return m, nil
		case StateRunning:
			return m.handleRunningKey(msg)
		case StatePaused:
			return m.handlePausedKey(msg)
		case StateConfirmQuit:
			return m.handleConfirmQuitKey(msg)
		case StateGameOver:
			switch msg.String() {
			case "q":
				return m, tea.Quit
			case "r":
				m.reset()
				return m, nil
			}
			return m, nil
		}
		return m, nil
	case tickMsg:
		switch m.state {
		case StateCountdown:
			if m.countdown > 1 {
				m.countdown--
				return m, countdownCmd()
			}
			m.countdown = 0
			m.state = StateRunning
			return m, tickCmd(m.tickRate)
		case StateRunning:
			if err := m.step(); err != nil {
				m.state = StateGameOver
				m.err = err
				return m, nil
			}
			if m.state == StateRunning {
				return m, tickCmd(m.tickRate)
			}
			return m, nil
		default:
			return m, nil
		}
	case tea.WindowSizeMsg:
		m.termW = msg.Width
		m.termH = msg.Height
		return m, nil
	default:
		return m, nil
	}
}

func (m Model) handleMenuKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q":
		return m, tea.Quit
	case "up", "w":
		if m.selectedDifficulty > 0 {
			m.selectedDifficulty--
		}
	case "down", "s":
		if m.selectedDifficulty < len(m.difficulties)-1 {
			m.selectedDifficulty++
		}
	case "enter", " ":
		m.startCountdown()
		return m, countdownCmd()
	}
	return m, nil
}

func (m Model) handleRunningKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "p":
		m.state = StatePaused
		return m, nil
	case "q":
		m.confirmQuitFrom = StateRunning
		m.state = StateConfirmQuit
		return m, nil
	case "up", "w":
		m.setDirection(Up)
	case "down", "s":
		m.setDirection(Down)
	case "left", "a":
		m.setDirection(Left)
	case "right", "d":
		m.setDirection(Right)
	}
	return m, nil
}

func (m Model) handlePausedKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "p":
		m.state = StateRunning
		return m, tickCmd(m.tickRate)
	case "q":
		m.confirmQuitFrom = StatePaused
		m.state = StateConfirmQuit
		return m, nil
	}
	return m, nil
}

func (m Model) handleConfirmQuitKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "enter":
		return m, tea.Quit
	case "n", "esc", "q":
		m.state = m.confirmQuitFrom
		if m.state == StateRunning {
			return m, tickCmd(m.tickRate)
		}
	}
	return m, nil
}

func (m *Model) step() error {
	if len(m.snake) == 0 {
		return errors.New("snake is empty")
	}

	nextHead := stepPoint(m.snake[0], m.dir)
	if nextHead.X < 0 || nextHead.X >= m.width || nextHead.Y < 0 || nextHead.Y >= m.height {
		m.state = StateGameOver
		return nil
	}

	grow := nextHead == m.food
	if willCollideWithSnake(nextHead, m.snake, grow) {
		m.state = StateGameOver
		return nil
	}

	m.snake = moveSnake(m.snake, nextHead, grow)
	if !grow {
		return nil
	}

	m.score++
	if m.score > m.bestScore {
		m.bestScore = m.score
		if m.scoreFilePath != "" {
			if err := saveBestScore(m.scoreFilePath, m.bestScore); err != nil {
				m.err = err
			}
		}
	}
	food, err := randomEmptyPoint(m.width, m.height, m.snake, m.rng)
	if err != nil {
		m.state = StateGameOver
		m.err = fmt.Errorf("board full: you win with score %d", m.score)
		return nil
	}
	m.food = food
	return nil
}

func (m *Model) setDirection(next Direction) {
	if isOpposite(m.dir, next) {
		return
	}
	m.dir = next
}

func stepPoint(p Point, d Direction) Point {
	switch d {
	case Up:
		return Point{X: p.X, Y: p.Y - 1}
	case Down:
		return Point{X: p.X, Y: p.Y + 1}
	case Left:
		return Point{X: p.X - 1, Y: p.Y}
	case Right:
		return Point{X: p.X + 1, Y: p.Y}
	default:
		return p
	}
}

func isOpposite(current, next Direction) bool {
	return (current == Up && next == Down) ||
		(current == Down && next == Up) ||
		(current == Left && next == Right) ||
		(current == Right && next == Left)
}

func moveSnake(snake []Point, nextHead Point, grow bool) []Point {
	if len(snake) == 0 {
		return []Point{nextHead}
	}

	if grow {
		moved := make([]Point, 0, len(snake)+1)
		moved = append(moved, nextHead)
		moved = append(moved, snake...)
		return moved
	}

	moved := make([]Point, 0, len(snake))
	moved = append(moved, nextHead)
	moved = append(moved, snake[:len(snake)-1]...)
	return moved
}

func willCollideWithSnake(nextHead Point, snake []Point, grow bool) bool {
	if len(snake) == 0 {
		return false
	}

	limit := len(snake)
	if !grow {
		limit--
	}

	for i := 0; i < limit; i++ {
		if snake[i] == nextHead {
			return true
		}
	}
	return false
}

func randomEmptyPoint(width, height int, snake []Point, rng interface {
	Intn(int) int
}) (Point, error) {
	total := width * height
	if total <= len(snake) {
		return Point{}, errors.New("no empty cells available")
	}

	occupied := make(map[Point]struct{}, len(snake))
	for _, segment := range snake {
		occupied[segment] = struct{}{}
	}

	for attempts := 0; attempts < total*2; attempts++ {
		candidate := Point{X: rng.Intn(width), Y: rng.Intn(height)}
		if _, blocked := occupied[candidate]; !blocked {
			return candidate, nil
		}
	}

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			candidate := Point{X: x, Y: y}
			if _, blocked := occupied[candidate]; !blocked {
				return candidate, nil
			}
		}
	}

	return Point{}, errors.New("failed to find empty cell")
}
