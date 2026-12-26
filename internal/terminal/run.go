package terminal

import (
	tea "github.com/charmbracelet/bubbletea"
)

// RunApp launches the standalone Bubble Tea terminal application in alt-screen mode.
func RunApp(cfg AppConfig) error {
	model := NewAppModel(cfg)
	prog := tea.NewProgram(
		model,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)
	_, err := prog.Run()
	return err
}
