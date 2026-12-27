package commands

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/mtntasci/AlafGadget/internal/report"
	"github.com/mtntasci/AlafGadget/internal/ui"
)

const defaultExportFilename = "alafgadget-report.json"

// ExportCommand writes the most recent scan report to a JSON file.
type ExportCommand struct{}

// NewExportCommand creates an ExportCommand.
func NewExportCommand() *ExportCommand { return &ExportCommand{} }

func (c *ExportCommand) Name() string        { return "export" }
func (c *ExportCommand) Description() string { return "Export last scan result to a JSON file" }
func (c *ExportCommand) Usage() string       { return "export [file.json]" }

func (c *ExportCommand) Run(_ context.Context, args []string, env Env) (OutputBlock, error) {
	if env.LastReport == nil {
		return OutputBlock{}, fmt.Errorf("no scan result available yet — run 'scan' first")
	}

	outPath := defaultExportFilename
	if len(args) > 0 && strings.TrimSpace(args[0]) != "" {
		outPath = strings.TrimSpace(args[0])
	}
	if !filepath.IsAbs(outPath) && env.WorkDir != "" && env.WorkDir != "." {
		outPath = filepath.Join(env.WorkDir, outPath)
	}

	if err := report.WriteJSONFile(outPath, *env.LastReport); err != nil {
		return OutputBlock{}, err
	}

	theme := ui.NewTheme(io.Discard, env.ColorEnabled)
	box := theme.PassBox
	if env.Width > 20 && env.Width < 78 {
		box = box.Width(env.Width - 4)
	}

	body := box.Render(
		theme.PassBadge.Render("JSON Report Exported") + "\n" +
			fmt.Sprintf("Saved to: %s (%d finding(s))", outPath, env.LastReport.Summary.TotalFindings),
	)

	return OutputBlock{
		Title:      "Export JSON",
		Body:       body,
		StatusText: "Exported JSON to " + outPath,
	}, nil
}
