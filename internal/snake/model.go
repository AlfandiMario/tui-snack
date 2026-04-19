package snake

import (
	"math/rand"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type GameState int

const (
	StateMenu GameState = iota
	StateCountdown
	StateRunning
	StatePaused
	StateConfirmQuit
	StateGameOver
)

type Direction int

const (
	Up Direction = iota
	Down
	Left
	Right
)

type Point struct {
	X int
	Y int
}

type Theme struct {
	Title    lipgloss.Style
	Wall     lipgloss.Style
	Head     lipgloss.Style
	Body     lipgloss.Style
	Food     lipgloss.Style
	Empty    lipgloss.Style
	TileA    lipgloss.Style
	TileB    lipgloss.Style
	HUD      lipgloss.Style
	GameOver lipgloss.Style
	Error    lipgloss.Style
}

type Difficulty struct {
	Name     string
	TickRate time.Duration
}

type Model struct {
	width    int
	height   int
	tickRate time.Duration
	termW    int
	termH    int

	snake []Point
	dir   Direction
	food  Point

	score     int
	bestScore int
	state     GameState
	err       error

	difficulties       []Difficulty
	selectedDifficulty int
	countdown          int
	confirmQuitFrom    GameState
	scoreFilePath      string

	rng   *rand.Rand
	theme Theme
}

func NewModel(width, height int, tickRate time.Duration, seed int64) Model {
	if width < 8 {
		width = 8
	}
	if height < 8 {
		height = 8
	}
	if tickRate <= 0 {
		tickRate = 120 * time.Millisecond
	}

	m := Model{
		width:    width,
		height:   height,
		tickRate: tickRate,
		difficulties: []Difficulty{
			{Name: "Easy", TickRate: 180 * time.Millisecond},
			{Name: "Medium", TickRate: 120 * time.Millisecond},
			{Name: "Hard", TickRate: 90 * time.Millisecond},
			{Name: "Extreme", TickRate: 65 * time.Millisecond},
		},
		selectedDifficulty: 1,
		rng:                rand.New(rand.NewSource(seed)),
		theme:              defaultTheme(),
	}
	m.reset()
	scoreFilePath, err := defaultScoreFilePath()
	if err == nil {
		m.scoreFilePath = scoreFilePath
		bestScore, loadErr := loadBestScore(scoreFilePath)
		if loadErr == nil {
			m.bestScore = bestScore
		} else {
			m.err = loadErr
		}
	} else {
		m.err = err
	}
	return m
}

func defaultTheme() Theme {
	return Theme{
		Title: lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#005f87", Dark: "#5fd7ff"}).Bold(true),
		Wall:  lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#666666", Dark: "#9e9e9e"}),
		Head:  lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#008700", Dark: "#5fff5f"}).Bold(true),
		Body:  lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#00af5f", Dark: "#00ff87"}),
		Food:  lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#af0000", Dark: "#ff5f5f"}).Bold(true),
		Empty: lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#c6c6c6", Dark: "#444444"}),
		TileA: lipgloss.NewStyle().Background(lipgloss.AdaptiveColor{Light: "#7ea7b8", Dark: "#2b4c57"}),
		TileB: lipgloss.NewStyle().Background(lipgloss.AdaptiveColor{Light: "#95bac8", Dark: "#345966"}),
		HUD:   lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#444444", Dark: "#c6c6c6"}),
		GameOver: lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#870000", Dark: "#ff5f5f"}).
			Bold(true),
		Error: lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#870000", Dark: "#ff0000"}),
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m *Model) reset() {
	centerX := m.width / 2
	centerY := m.height / 2

	m.snake = []Point{
		{X: centerX, Y: centerY},
		{X: centerX - 1, Y: centerY},
		{X: centerX - 2, Y: centerY},
	}
	m.dir = Right
	m.score = 0
	m.state = StateMenu
	m.countdown = 0
	m.err = nil

	food, err := randomEmptyPoint(m.width, m.height, m.snake, m.rng)
	if err != nil {
		m.state = StateGameOver
		m.err = err
		return
	}
	m.food = food
}

func (m *Model) startCountdown() {
	m.tickRate = m.difficulties[m.selectedDifficulty].TickRate
	m.state = StateCountdown
	m.countdown = 3
}
