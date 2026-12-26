package terminal

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/mtntasci/AlafGadget/internal/commands"
	"github.com/mtntasci/AlafGadget/internal/system"
	"github.com/mtntasci/AlafGadget/internal/ui"
)

// ProjectSummary holds lightweight project metadata displayed on the welcome dashboard.
type ProjectSummary struct {
	Directory string
	Stacks    []string
	FileCount int
}

// RenderDashboard renders the AlafGadget banner, responsive SYSTEM and PROJECT cards,
// and the quick-start COMMANDS panel for the given terminal width.
func RenderDashboard(theme TUITheme, version string, width int, sys system.Snapshot, proj ProjectSummary, cmds []commands.Command) string {
	if width < 60 {
		width = 80
	}

	var sections []string

	// 1. Opening TrueColor gradient banner with a clean top margin.
	sections = append(sections, "\n"+ui.RenderBanner(theme.Base, version))

	// 2. Responsive SYSTEM and PROJECT cards (side-by-side on wide terminals, stacked on narrow).
	sideBySide := width >= 96
	cardWidth := width - 4
	if sideBySide {
		cardWidth = (width - 6) / 2
		if cardWidth > 58 {
			cardWidth = 58
		}
	} else if cardWidth > 76 {
		cardWidth = 76
	}

	sysCard := renderSystemCard(theme, cardWidth, sys)
	projCard := renderProjectCard(theme, cardWidth, proj)

	if sideBySide {
		sections = append(sections, lipgloss.JoinHorizontal(lipgloss.Top, sysCard, "  ", projCard))
	} else {
		sections = append(sections, lipgloss.JoinVertical(lipgloss.Left, sysCard, projCard))
	}

	// 3. Quick-start COMMANDS guide panel.
	cmdWidth := cardWidth
	if sideBySide {
		cmdWidth = cardWidth*2 + 2
	}
	sections = append(sections, renderCommandsCard(theme, cmdWidth, cmds))

	return strings.Join(sections, "\n\n")
}

func renderSystemCard(theme TUITheme, width int, sys system.Snapshot) string {
	lbl := func(name string) string {
		return theme.Label.Render(fmt.Sprintf("%-8s", name))
	}

	osVal := sys.OSDisplay
	if osVal == "" {
		osVal = "Detecting..."
	}
	if sys.OSUpdateHint != "" {
		osVal += " " + theme.WarnBadge.Render("("+sys.OSUpdateHint+")")
	}

	lines := []string{
		theme.CardTitle.Render("SYSTEM"),
		fmt.Sprintf("%s %s", lbl("OS"), theme.Value.Render(osVal)),
		fmt.Sprintf("%s %s", lbl("ARCH"), theme.Value.Render(sys.Arch)),
	}

	if sys.CPUAvailable {
		lines = append(lines, fmt.Sprintf("%s %s %.1f%%",
			lbl("CPU"),
			theme.BarFill.Render(commands.RenderBar(sys.CPUPercent, 10)),
			sys.CPUPercent,
		))
	}
	if sys.MemAvailable {
		lines = append(lines, fmt.Sprintf("%s %s %.1f/%.1f GB",
			lbl("MEMORY"),
			theme.BarMem.Render(commands.RenderBar(sys.MemPercent, 10)),
			sys.MemUsedGB, sys.MemTotalGB,
		))
	}
	if sys.DiskAvailable {
		lines = append(lines, fmt.Sprintf("%s %s %.0f%%",
			lbl("DISK"),
			theme.BarDisk.Render(commands.RenderBar(sys.DiskPercent, 10)),
			sys.DiskPercent,
		))
	}
	if sys.TempAvailable {
		lines = append(lines, fmt.Sprintf("%s %.1f°C", lbl("TEMP"), sys.CPUTempC))
	}

	return theme.CardBorder.Width(width).Render(strings.Join(lines, "\n"))
}

func renderProjectCard(theme TUITheme, width int, proj ProjectSummary) string {
	lbl := func(name string) string {
		return theme.Label.Render(fmt.Sprintf("%-10s", name))
	}

	dirDisplay := proj.Directory
	if dirDisplay == "" {
		dirDisplay = "."
	} else {
		dirDisplay = filepath.Base(dirDisplay)
	}

	stacksDisplay := "Generic"
	if len(proj.Stacks) > 0 {
		stacksDisplay = strings.Join(proj.Stacks, " · ")
	}

	lines := []string{
		theme.CardTitle.Render("PROJECT"),
		fmt.Sprintf("%s %s", lbl("DIRECTORY"), theme.Value.Render(dirDisplay)),
		fmt.Sprintf("%s %s", lbl("STACKS"), theme.Badge.Render(stacksDisplay)),
		fmt.Sprintf("%s %s", lbl("FILES"), theme.Value.Render(commands.FormatCount(proj.FileCount))),
	}

	return theme.CardBorder.Width(width).Render(strings.Join(lines, "\n"))
}

func renderCommandsCard(theme TUITheme, width int, cmds []commands.Command) string {
	lines := []string{theme.CardTitle.Render("COMMANDS")}
	for _, c := range cmds {
		lines = append(lines, fmt.Sprintf("  %s  %s",
			theme.CmdName.Render(fmt.Sprintf("%-12s", c.Name())),
			theme.Value.Render(c.Description()),
		))
	}
	return theme.CardBorder.Width(width).Render(strings.Join(lines, "\n"))
}
