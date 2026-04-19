package snake

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) View() string {
	if len(m.snake) == 0 {
		return m.theme.Error.Render("snake unavailable")
	}

	var b strings.Builder
	b.WriteString(m.theme.Title.Render("RETRO SNAKE"))
	switch m.state {
	case StateMenu:
		b.WriteString("\n\n")
		b.WriteString(m.theme.HUD.Render("Select difficulty and press Enter to start"))
		b.WriteString("\n\n")
		for i, difficulty := range m.difficulties {
			prefix := "  "
			if i == m.selectedDifficulty {
				prefix = "> "
			}
			b.WriteString(m.theme.HUD.Render(fmt.Sprintf("%s%s", prefix, difficulty.Name)))
			b.WriteString("\n")
		}
		b.WriteString("\n")
		b.WriteString(m.theme.HUD.Render("Use ↑/↓ or W/S, Enter to start, q to quit"))
		b.WriteString("\n")
		return m.placeContentCentered(b.String(), 42, 12)
	default:
		b.WriteString("\n")
		b.WriteString(m.theme.HUD.Render(fmt.Sprintf("Score: %d  Best: %d  Difficulty: %s  Move: arrows/WASD  Pause: p", m.score, m.bestScore, m.difficulties[m.selectedDifficulty].Name)))
		b.WriteString("\n\n")
	}

	head := m.snake[0]
	body := make(map[Point]struct{}, len(m.snake)-1)
	for i := 1; i < len(m.snake); i++ {
		body[m.snake[i]] = struct{}{}
	}

	b.WriteString(m.theme.Wall.Render("┌" + strings.Repeat("─", m.width) + "┐"))
	b.WriteString("\n")
	for y := 0; y < m.height; y++ {
		b.WriteString(m.theme.Wall.Render("│"))
		for x := 0; x < m.width; x++ {
			cell := Point{X: x, Y: y}
			switch {
			case cell == head:
				b.WriteString(m.theme.Head.Render("█"))
			case cell == m.food:
				b.WriteString(m.theme.Food.Render("◆"))
			default:
				if _, ok := body[cell]; ok {
					b.WriteString(m.theme.Body.Render("▓"))
				} else {
					b.WriteString(m.theme.Empty.Render("·"))
				}
			}
		}
		b.WriteString(m.theme.Wall.Render("│"))
		b.WriteString("\n")
	}
	b.WriteString(m.theme.Wall.Render("└" + strings.Repeat("─", m.width) + "┘"))

	if m.state == StateCountdown {
		b.WriteString("\n\n")
		b.WriteString(m.theme.Title.Render(fmt.Sprintf("Starting in %d...", m.countdown)))
	}
	if m.state == StateConfirmQuit {
		b.WriteString("\n\n")
		b.WriteString(m.theme.GameOver.Render("Quit current game? (y = yes, n = no)"))
	}
	if m.state == StatePaused {
		b.WriteString("\n\n")
		b.WriteString(m.theme.GameOver.Render("PAUSED — press p to resume or q to quit"))
	}
	if m.state == StateGameOver {
		b.WriteString("\n\n")
		b.WriteString(m.theme.GameOver.Render("GAME OVER — press r to restart or q to quit"))
	}
	if m.err != nil {
		b.WriteString("\n")
		b.WriteString(m.theme.Error.Render(m.err.Error()))
	}
	b.WriteString("\n")

	return m.placeContentCentered(b.String(), m.width+2, m.height+8)
}

func (m Model) placeContentCentered(content string, minW, minH int) string {
	if m.termW <= 0 || m.termH <= 0 {
		return content
	}
	if m.termW < minW || m.termH < minH {
		msg := m.theme.Error.Render(fmt.Sprintf("Terminal too small (%dx%d). Need at least %dx%d.", m.termW, m.termH, minW, minH))
		return lipgloss.Place(m.termW, m.termH, lipgloss.Center, lipgloss.Center, msg)
	}
	return lipgloss.Place(m.termW, m.termH, lipgloss.Center, lipgloss.Center, content)
}
