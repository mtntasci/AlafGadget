package commands

import (
	"context"
	"fmt"
	"io"
	"runtime"
	"strings"
	"time"

	"github.com/mtntasci/AlafGadget/internal/advisories"
	"github.com/mtntasci/AlafGadget/internal/checks/configuration"
	"github.com/mtntasci/AlafGadget/internal/checks/dependencies"
	"github.com/mtntasci/AlafGadget/internal/checks/docker"
	"github.com/mtntasci/AlafGadget/internal/checks/permissions"
	"github.com/mtntasci/AlafGadget/internal/checks/secrets"
	"github.com/mtntasci/AlafGadget/internal/checks/sql"
	"github.com/mtntasci/AlafGadget/internal/cli"
	"github.com/mtntasci/AlafGadget/internal/engine"
	"github.com/mtntasci/AlafGadget/internal/model"
	"github.com/mtntasci/AlafGadget/internal/project"
	"github.com/mtntasci/AlafGadget/internal/report"
	"github.com/mtntasci/AlafGadget/internal/scanner"
	"github.com/mtntasci/AlafGadget/internal/system"
	"github.com/mtntasci/AlafGadget/internal/ui"
)

// ScanCommand executes the full 6-check inspection pipeline and renders a unified report
// containing Security Findings, optional Recent Advisories, System Snapshot, and Scan Performance.
type ScanCommand struct{}

// NewScanCommand creates a ScanCommand.
func NewScanCommand() *ScanCommand { return &ScanCommand{} }

func (c *ScanCommand) Name() string { return "scan" }
func (c *ScanCommand) Description() string {
	return "Run security scan with findings, advisories, and metrics"
}
func (c *ScanCommand) Usage() string { return "scan [path] [--severity <level>] [--exclude <pattern>]" }

func (c *ScanCommand) Run(ctx context.Context, args []string, env Env) (OutputBlock, error) {
	cliArgs := append([]string{"scan"}, args...)
	cfg, err := cli.Parse(cliArgs)
	if err != nil {
		return OutputBlock{}, err
	}

	target := cfg.TargetPath
	if target == "." && env.WorkDir != "" && len(args) == 0 {
		target = env.WorkDir
	}

	start := time.Now()
	scanRes, err := scanner.Scan(target, scanner.Options{Excludes: cfg.Excludes})
	if err != nil {
		return OutputBlock{}, err
	}

	proj := scanRes.Project
	proj.TechStacks = project.DetectStacks(proj.Files)

	reg := engine.NewRegistry()
	_ = reg.Register(
		secrets.New(),
		sql.New(),
		docker.New(),
		permissions.New(),
		configuration.New(),
		dependencies.New(),
	)

	engRes := engine.New(reg).Run(ctx, proj)
	duration := time.Since(start)

	if ctx.Err() != nil {
		return OutputBlock{
			Title:      "Scan Canceled",
			Body:       "Scan canceled by user.",
			StatusText: "Scan canceled",
		}, nil
	}

	allErrors := make([]model.ScanError, 0, len(scanRes.Errors)+len(engRes.Errors))
	allErrors = append(allErrors, scanRes.Errors...)
	allErrors = append(allErrors, engRes.Errors...)

	rep := report.Build(report.BuildInput{
		Version:      env.Version,
		Target:       target,
		Project:      proj,
		MinSeverity:  cfg.MinSeverity,
		Duration:     duration,
		CheckResults: engRes.CheckResults,
		AllFindings:  engRes.Findings,
		Errors:       allErrors,
	})

	// Optional public advisories fetch (silently skipped when offline).
	advClient := env.AdvisoriesClient
	if advClient == nil {
		advClient = advisories.NewClient()
	}
	advRes := advClient.FetchRecent(ctx, proj.TechStacks, 5)

	// Collect system snapshot at scan completion.
	collectSys := env.CollectSystem
	if collectSys == nil {
		collectSys = system.Collect
	}
	sysSnap := collectSys(ctx, target)

	theme := ui.NewTheme(io.Discard, env.ColorEnabled)
	boxWidth := 74
	if env.Width > 24 && env.Width < 78 {
		boxWidth = env.Width - 4
	}
	ctxBox := theme.ContextBox.Width(boxWidth)

	var sections []string

	// Panel 1: Security Findings + Verdict.
	sections = append(sections, renderFindingsSection(rep, theme, boxWidth))

	// Panel 2: Recent Critical Advisories (only when online with matching/recent items).
	if !advRes.Offline && len(advRes.Items) > 0 {
		advLines := []string{theme.Accent.Render("Recent Critical Advisories (Last 10 Days)")}
		for _, a := range advRes.Items {
			sevStyle := theme.HighBadge
			if a.Severity == "critical" {
				sevStyle = theme.CriticalBadge
			}
			id := a.GHSAID
			if a.CVEID != "" {
				id = a.CVEID
			}
			summary := a.Summary
			if len(summary) > 64 {
				summary = summary[:61] + "..."
			}
			advLines = append(advLines, fmt.Sprintf("%s  %s  %s — %s",
				sevStyle.Render(strings.ToUpper(a.Severity)),
				theme.Bold.Render(id),
				theme.Muted.Render(a.Package),
				summary,
			))
		}
		sections = append(sections, ctxBox.Render(strings.Join(advLines, "\n")))
	}

	// Panel 3: System Snapshot.
	sysLines := []string{theme.Accent.Render("System Snapshot")}
	sysParts := []string{"OS: " + sysSnap.OSDisplay}
	if sysSnap.CPUAvailable {
		sysParts = append(sysParts, fmt.Sprintf("CPU: %.1f%%", sysSnap.CPUPercent))
	}
	if sysSnap.MemAvailable {
		sysParts = append(sysParts, fmt.Sprintf("RAM: %.1f / %.1f GB", sysSnap.MemUsedGB, sysSnap.MemTotalGB))
	}
	sysLines = append(sysLines, strings.Join(sysParts, "  ·  "))
	sections = append(sections, ctxBox.Render(strings.Join(sysLines, "\n")))

	// Panel 4: Scan Performance.
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)
	memMB := float64(memStats.Alloc) / (1024.0 * 1024.0)

	secs := duration.Seconds()
	filesPerSec := 0.0
	if secs > 0 {
		filesPerSec = float64(rep.Summary.FilesScanned) / secs
	}
	perfLines := []string{
		theme.Accent.Render("Scan Performance"),
		fmt.Sprintf("Duration: %dms  ·  Scanned: %s files  ·  Speed: %.0f files/s  ·  Mem: %.1f MB",
			rep.DurationMS,
			FormatCount(rep.Summary.FilesScanned),
			filesPerSec,
			memMB,
		),
	}
	sections = append(sections, ctxBox.Render(strings.Join(perfLines, "\n")))

	status := fmt.Sprintf("Scan complete: %d finding(s) in %dms", rep.Summary.TotalFindings, rep.DurationMS)
	return OutputBlock{
		Title:       "Scan Report",
		Body:        strings.Join(sections, "\n\n"),
		Sections:    sections,
		HasCritical: rep.Summary.Critical > 0,
		StatusText:  status,
	}, nil
}

func renderFindingsSection(rep report.Report, theme ui.Theme, boxWidth int) string {
	var b strings.Builder

	sep := theme.Muted.Render("  │  ")
	b.WriteString(fmt.Sprintf("  %s %d%s%s %d%s%s %d%s%s %d%s%s %d%s%s %d\n\n",
		theme.CriticalBadge.Render("CRITICAL"), rep.Summary.Critical, sep,
		theme.HighBadge.Render("HIGH"), rep.Summary.High, sep,
		theme.MediumBadge.Render("MEDIUM"), rep.Summary.Medium, sep,
		theme.LowBadge.Render("LOW"), rep.Summary.Low, sep,
		theme.InfoBadge.Render("INFO"), rep.Summary.Info, sep,
		theme.UnknownBadge.Render("UNKNOWN"), rep.Summary.ChecksUnknown,
	))

	label := func(name string) string {
		return theme.Muted.Render(fmt.Sprintf("%-9s", name))
	}

	if len(rep.Findings) == 0 {
		b.WriteString("  " + theme.PassBadge.Render("PASS") + "  No security findings detected.\n\n")
	} else {
		for _, f := range rep.Findings {
			b.WriteString(fmt.Sprintf("  %s  %s  %s · %s\n",
				theme.FailBadge.Render("FAIL"),
				theme.SeverityStyle(f.Severity).Render(strings.ToUpper(string(f.Severity))),
				theme.Bold.Render(f.RuleID),
				f.Title,
			))
			b.WriteString(fmt.Sprintf("  %s %s %s:%d:%d\n", theme.TreeBranch.Render("├─"), label("File"), f.File, f.Line, f.Column))
			if f.Evidence != "" {
				b.WriteString(fmt.Sprintf("  %s %s %s\n", theme.TreeBranch.Render("├─"), label("Evidence"), f.Evidence))
			}
			b.WriteString(fmt.Sprintf("  %s %s %s\n\n", theme.TreeBranch.Render("╰─"), label("Detail"), f.Description))
		}
	}

	blocking := rep.Summary.Critical + rep.Summary.High
	if blocking > 0 {
		b.WriteString(theme.BlockBox.Width(boxWidth).Render(
			theme.FailBadge.Render("Verdict: BLOCKED (Exit 1)") + "\n" +
				fmt.Sprintf("%d critical/high finding(s) require attention before commit or deploy.", blocking),
		))
	} else {
		b.WriteString(theme.PassBox.Width(boxWidth).Render(
			theme.PassBadge.Render("Verdict: PASSED (Exit 0)") + "\n" +
				"No critical or high-severity findings detected.",
		))
	}

	return b.String()
}
