// Package ui provides Lipgloss-based terminal themes, gradient banner rendering,
// TTY detection, and an interactive scan spinner for AlafGadget.
package ui

import (
	"io"
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/mtntasci/AlafGadget/internal/model"
)

// Theme holds color-aware styles adapted to the output writer and --no-color/NO_COLOR settings.
type Theme struct {
	ColorEnabled bool
	Renderer     *lipgloss.Renderer

	Muted      lipgloss.Style
	Bold       lipgloss.Style
	Accent     lipgloss.Style
	TreeBranch lipgloss.Style

	PassBadge    lipgloss.Style
	FailBadge    lipgloss.Style
	UnknownBadge lipgloss.Style

	CriticalBadge lipgloss.Style
	HighBadge     lipgloss.Style
	MediumBadge   lipgloss.Style
	LowBadge      lipgloss.Style
	InfoBadge     lipgloss.Style

	ContextBox lipgloss.Style
	PassBox    lipgloss.Style
	BlockBox   lipgloss.Style
	WarnBox    lipgloss.Style
}

// IsTTY reports whether w is backed by an interactive terminal character device.
func IsTTY(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}

// ShouldUseColor determines whether ANSI colors should be emitted based on
// the explicit --no-color flag, the NO_COLOR environment variable, and TTY detection.
func ShouldUseColor(w io.Writer, noColorFlag bool) bool {
	if noColorFlag {
		return false
	}
	if _, exists := os.LookupEnv("NO_COLOR"); exists {
		return false
	}
	return IsTTY(w)
}

// NewTheme builds a Theme for w. When colorEnabled is false, the renderer is forced to
// termenv.Ascii so Lipgloss emits zero ANSI escape sequences.
func NewTheme(w io.Writer, colorEnabled bool) Theme {
	if w == nil {
		w = io.Discard
	}
	r := lipgloss.NewRenderer(w)
	if colorEnabled {
		r.SetColorProfile(termenv.TrueColor)
	} else {
		r.SetColorProfile(termenv.Ascii)
	}

	style := func() lipgloss.Style { return r.NewStyle() }

	t := Theme{
		ColorEnabled: colorEnabled,
		Renderer:     r,
		Muted:        style().Foreground(lipgloss.Color("#8B949E")),
		Bold:         style().Bold(true),
		Accent:       style().Foreground(lipgloss.Color("#FF3B5C")).Bold(true),
		TreeBranch:   style().Foreground(lipgloss.Color("#586069")),

		PassBadge:    style().Bold(true).Foreground(lipgloss.Color("#22C55E")),
		FailBadge:    style().Bold(true).Foreground(lipgloss.Color("#FF3B5C")),
		UnknownBadge: style().Bold(true).Foreground(lipgloss.Color("#EAB308")),

		CriticalBadge: style().Bold(true).Foreground(lipgloss.Color("#FF3B5C")),
		HighBadge:     style().Bold(true).Foreground(lipgloss.Color("#F97316")),
		MediumBadge:   style().Bold(true).Foreground(lipgloss.Color("#EAB308")),
		LowBadge:      style().Bold(true).Foreground(lipgloss.Color("#C084FC")),
		InfoBadge:     style().Bold(true).Foreground(lipgloss.Color("#94A3B8")),

		ContextBox: style().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#8B5CF6")).
			Padding(0, 2).
			Width(74),
		PassBox: style().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#22C55E")).
			Padding(0, 2).
			Width(74),
		BlockBox: style().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#FF3B5C")).
			Padding(0, 2).
			Width(74),
		WarnBox: style().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#EAB308")).
			Padding(0, 2).
			Width(74),
	}

	return t
}

// SeverityStyle returns the badge style corresponding to sev.
func (t Theme) SeverityStyle(sev model.Severity) lipgloss.Style {
	switch sev {
	case model.SeverityCritical:
		return t.CriticalBadge
	case model.SeverityHigh:
		return t.HighBadge
	case model.SeverityMedium:
		return t.MediumBadge
	case model.SeverityLow:
		return t.LowBadge
	default:
		return t.InfoBadge
	}
}
