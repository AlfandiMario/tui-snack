package main

import (
	"fmt"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"tui-snack/internal/snake"
)

func main() {
	model := snake.NewModel(20, 20, 120*time.Millisecond, time.Now().UnixNano())
	program := tea.NewProgram(model, tea.WithAltScreen())

	if _, err := program.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "snake exited with error: %v\n", err)
		os.Exit(1)
	}
}
