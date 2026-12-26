package commands

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/mtntasci/AlafGadget/internal/ui"
)

// HelpCommand lists available interactive commands and keyboard shortcuts.
type HelpCommand struct{}

// NewHelpCommand creates a HelpCommand.
func NewHelpCommand() *HelpCommand { return &HelpCommand{} }

func (c *HelpCommand) Name() string        { return "help" }
func (c *HelpCommand) Description() string { return "Show command reference and keyboard shortcuts" }
func (c *HelpCommand) Usage() string       { return "help" }

func (c *HelpCommand) Run(_ context.Context, _ []string, env Env) (OutputBlock, error) {
	theme := ui.NewTheme(io.Discard, env.ColorEnabled)

	lines := []string{theme.Accent.Render("Available Commands")}
	if env.Registry != nil {
		for _, cmd := range env.Registry.All() {
			lines = append(lines, fmt.Sprintf("  %s  %s",
				theme.Bold.Render(fmt.Sprintf("%-14s", cmd.Name())),
				cmd.Description(),
			))
		}
	}

	lines = append(lines, "")
	lines = append(lines, theme.Accent.Render("Keyboard Shortcuts"))
	lines = append(lines, fmt.Sprintf("  %s  Navigate command history", theme.Muted.Render(fmt.Sprintf("%-14s", "Up / Down"))))
	lines = append(lines, fmt.Sprintf("  %s  Autocomplete command name", theme.Muted.Render(fmt.Sprintf("%-14s", "Tab"))))
	lines = append(lines, fmt.Sprintf("  %s  Scroll output viewport", theme.Muted.Render(fmt.Sprintf("%-14s", "PgUp / PgDn"))))
	lines = append(lines, fmt.Sprintf("  %s  Clear screen and return to dashboard", theme.Muted.Render(fmt.Sprintf("%-14s", "Ctrl+L"))))
	lines = append(lines, fmt.Sprintf("  %s  Cancel running scan or exit app", theme.Muted.Render(fmt.Sprintf("%-14s", "Ctrl+C"))))

	box := theme.ContextBox
	if env.Width > 20 && env.Width < 78 {
		box = box.Width(env.Width - 4)
	}

	return OutputBlock{
		Title:      "Help",
		Body:       box.Render(strings.Join(lines, "\n")),
		StatusText: "Showing help",
	}, nil
}
