package terminal

import (
	"io"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/mtntasci/AlafGadget/internal/ui"
)

// TUITheme defines Lipgloss styles for the standalone Bubble Tea terminal application
// using the Crimson Red (#FF3B5C) to Electric Purple (#8B5CF6) palette.
type TUITheme struct {
	Base         ui.Theme
	ColorEnabled bool
	Renderer     *lipgloss.Renderer

	CardBorder       lipgloss.Style
	CardTitle        lipgloss.Style
	Label            lipgloss.Style
	Value            lipgloss.Style
	Badge            lipgloss.Style
	WarnBadge        lipgloss.Style
	PromptPrefix     lipgloss.Style
	PromptBar        lipgloss.Style
	StatusBar        lipgloss.Style
	ErrorText        lipgloss.Style
	CriticalAlert    lipgloss.Style
	CriticalAlertDim lipgloss.Style
	BarFill          lipgloss.Style
	BarMem           lipgloss.Style
	BarDisk          lipgloss.Style
	CmdName          lipgloss.Style
	CmdHeader        lipgloss.Style
}

// NewTUITheme builds a TUITheme adapted to colorEnabled.
func NewTUITheme(w io.Writer, colorEnabled bool) TUITheme {
	if w == nil {
		w = io.Discard
	}
	base := ui.NewTheme(w, colorEnabled)
	r := base.Renderer
	if !colorEnabled {
		r.SetColorProfile(termenv.Ascii)
	}
	s := func() lipgloss.Style { return r.NewStyle() }

	return TUITheme{
		Base:         base,
		ColorEnabled: colorEnabled,
		Renderer:     r,

		CardBorder: s().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#8B5CF6")).
			Padding(0, 2),
		CardTitle: s().
			Bold(true).
			Foreground(lipgloss.Color("#FF3B5C")),
		Label: s().
			Foreground(lipgloss.Color("#8B949E")),
		Value: s().
			Foreground(lipgloss.Color("#F1F5F9")),
		Badge: s().
			Bold(true).
			Foreground(lipgloss.Color("#C084FC")),
		WarnBadge: s().
			Bold(true).
			Foreground(lipgloss.Color("#EAB308")),
		PromptPrefix: s().
			Bold(true).
			Foreground(lipgloss.Color("#FF3B5C")),
		PromptBar: s().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#8B5CF6")).
			Padding(0, 1),
		StatusBar: s().
			Foreground(lipgloss.Color("#94A3B8")),
		ErrorText: s().
			Bold(true).
			Foreground(lipgloss.Color("#FF3B5C")),
		CriticalAlert: s().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#FF3B5C")).
			Padding(0, 1),
		CriticalAlertDim: s().
			Bold(true).
			Foreground(lipgloss.Color("#FF3B5C")).
			Padding(0, 1),
		BarFill: s().Foreground(lipgloss.Color("#FF3B5C")),
		BarMem:  s().Foreground(lipgloss.Color("#8B5CF6")),
		BarDisk: s().Foreground(lipgloss.Color("#22C55E")),
		CmdName: s().Bold(true).Foreground(lipgloss.Color("#FF3B5C")),
		CmdHeader: s().
			Bold(true).
			Foreground(lipgloss.Color("#A855F7")),
	}
}
