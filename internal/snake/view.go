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
	}

	board := m.renderBoard()
	boardBlock := lipgloss.JoinVertical(
		lipgloss.Left,
		m.theme.Title.Render("RETRO SNAKE"),
		"",
		board,
	)
	sidePanel := m.renderSidePanel()
	content := lipgloss.JoinHorizontal(lipgloss.Top, boardBlock, "   ", sidePanel)

	if stateBanner := m.renderStateBanner(); stateBanner != "" {
		content = lipgloss.JoinVertical(lipgloss.Left, content, "", stateBanner)
	}
	if m.err != nil {
		content = lipgloss.JoinVertical(lipgloss.Left, content, "", m.theme.Error.Render(m.err.Error()))
	}
	content += "\n"

	return m.placeContentCentered(content, lipgloss.Width(content), lipgloss.Height(content))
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

func (m Model) renderBoard() string {
	head := m.snake[0]
	body := make(map[Point]struct{}, len(m.snake)-1)
	for i := 1; i < len(m.snake); i++ {
		body[m.snake[i]] = struct{}{}
	}

	var b strings.Builder
	b.WriteString(m.theme.Wall.Render("┌" + strings.Repeat("─", renderedBoardInnerWidth(m.width)) + "┐"))
	b.WriteString("\n")
	for y := 0; y < m.height; y++ {
		for row := 0; row < cellHeight; row++ {
			b.WriteString(m.theme.Wall.Render("│"))
			for x := 0; x < m.width; x++ {
				cell := Point{X: x, Y: y}
				b.WriteString(m.renderCell(cell, head, body))
			}
			b.WriteString(m.theme.Wall.Render("│"))
			b.WriteString("\n")
		}
	}
	b.WriteString(m.theme.Wall.Render("└" + strings.Repeat("─", renderedBoardInnerWidth(m.width)) + "┘"))

	return b.String()
}

func (m Model) renderCell(cell Point, head Point, body map[Point]struct{}) string {
	switch {
	case cell == head:
		return m.theme.Head.Render(strings.Repeat("█", cellWidth))
	case cell == m.food:
		return m.theme.Food.Render(strings.Repeat("◆", cellWidth))
	default:
		if _, ok := body[cell]; ok {
			return m.theme.Body.Render(strings.Repeat("▓", cellWidth))
		}
		if (cell.X+cell.Y)%2 == 0 {
			return m.theme.TileA.Render(strings.Repeat(" ", cellWidth))
		}
		return m.theme.TileB.Render(strings.Repeat(" ", cellWidth))
	}
}

func (m Model) renderSidePanel() string {
	var b strings.Builder
	b.WriteString(m.theme.HUD.Render("SCORE"))
	b.WriteString("\n")
	b.WriteString(m.theme.HUD.Render(fmt.Sprintf("Current: %d", m.score)))
	b.WriteString("\n")
	b.WriteString(m.theme.HUD.Render(fmt.Sprintf("Best:    %d", m.bestScore)))
	b.WriteString("\n\n")
	b.WriteString(m.theme.HUD.Render("DIFFICULTY"))
	b.WriteString("\n")
	b.WriteString(m.theme.HUD.Render(m.difficulties[m.selectedDifficulty].Name))
	b.WriteString("\n\n")
	b.WriteString(m.theme.HUD.Render("CONTROLS"))
	b.WriteString("\n")
	b.WriteString(m.theme.HUD.Render("Move: arrows/WASD"))
	b.WriteString("\n")
	b.WriteString(m.theme.HUD.Render("Pause: p"))
	b.WriteString("\n")
	b.WriteString(m.theme.HUD.Render("Quit: q"))
	b.WriteString("\n")
	b.WriteString(m.theme.HUD.Render("Restart: r"))
	return b.String()
}

func (m Model) renderStateBanner() string {
	switch m.state {
	case StateCountdown:
		return m.theme.Title.Render(fmt.Sprintf("Starting in %d...", m.countdown))
	case StateConfirmQuit:
		return m.theme.GameOver.Render("Quit current game? (y = yes, n = no)")
	case StatePaused:
		return m.theme.GameOver.Render("PAUSED — press p to resume or q to quit")
	case StateGameOver:
		return m.theme.GameOver.Render("GAME OVER — press r to restart or q to quit")
	default:
		return ""
	}
}
