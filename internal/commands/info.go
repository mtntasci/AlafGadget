package commands

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/mtntasci/AlafGadget/internal/system"
	"github.com/mtntasci/AlafGadget/internal/ui"
)

// InfoCommand displays live cross-platform host telemetry inside a Lipgloss panel.
type InfoCommand struct{}

// NewInfoCommand creates an InfoCommand.
func NewInfoCommand() *InfoCommand { return &InfoCommand{} }

func (c *InfoCommand) Name() string { return "info" }
func (c *InfoCommand) Description() string {
	return "Show live system telemetry (OS, CPU, RAM, Disk, Temp)"
}
func (c *InfoCommand) Usage() string { return "info" }

func (c *InfoCommand) Run(ctx context.Context, _ []string, env Env) (OutputBlock, error) {
	collect := env.CollectSystem
	if collect == nil {
		collect = system.Collect
	}
	snap := collect(ctx, env.WorkDir)
	theme := ui.NewTheme(io.Discard, env.ColorEnabled)

	label := func(name string) string {
		return theme.Muted.Render(fmt.Sprintf("%-10s", name))
	}

	osLine := snap.OSDisplay
	if snap.OSUpdateHint != "" {
		osLine += " " + theme.UnknownBadge.Render("("+snap.OSUpdateHint+")")
	}

	lines := []string{
		theme.Accent.Render("System Telemetry"),
		fmt.Sprintf("%s %s", label("OS"), osLine),
		fmt.Sprintf("%s %s", label("Arch"), snap.Arch),
	}

	if snap.Hostname != "" {
		lines = append(lines, fmt.Sprintf("%s %s", label("Host"), snap.Hostname))
	}
	if snap.CPUAvailable {
		lines = append(lines, fmt.Sprintf("%s %s  %.1f%%", label("CPU"), theme.Accent.Render(RenderBar(snap.CPUPercent, 16)), snap.CPUPercent))
	}
	if snap.MemAvailable {
		lines = append(lines, fmt.Sprintf("%s %s  %.1f / %.1f GB (%.0f%%)",
			label("Memory"),
			theme.LowBadge.Render(RenderBar(snap.MemPercent, 16)),
			snap.MemUsedGB, snap.MemTotalGB, snap.MemPercent,
		))
	}
	if snap.DiskAvailable {
		lines = append(lines, fmt.Sprintf("%s %s  %.0f%% (%.1f / %.1f GB)",
			label("Disk"),
			theme.PassBadge.Render(RenderBar(snap.DiskPercent, 16)),
			snap.DiskPercent, snap.DiskUsedGB, snap.DiskTotalGB,
		))
	}
	if snap.TempAvailable {
		lines = append(lines, fmt.Sprintf("%s %.1f°C", label("Temp"), snap.CPUTempC))
	}

	box := theme.ContextBox
	if env.Width > 20 && env.Width < 78 {
		box = box.Width(env.Width - 4)
	}

	return OutputBlock{
		Title:      "System Info",
		Body:       box.Render(strings.Join(lines, "\n")),
		StatusText: "System telemetry collected",
	}, nil
}
