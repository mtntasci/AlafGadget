// Package app orchestrates the end-to-end AlafGadget CLI workflow:
// CLI parsing -> directory scan -> stack detection -> check execution -> reporting -> exit code.
package app

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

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
	"github.com/mtntasci/AlafGadget/internal/ui"
)

const (
	ExitOK      = 0
	ExitBlocked = 1
	ExitError   = 2
)

// Run executes AlafGadget using standard output and error streams and returns the process exit code.
func Run(args []string) int {
	return RunWithIO(args, os.Stdout, os.Stderr)
}

// RunWithIO executes AlafGadget with explicit output streams, enabling deterministic integration tests.
func RunWithIO(args []string, stdout, stderr io.Writer) int {
	cfg, err := cli.Parse(args)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\nRun 'alafgadget help' for usage.\n", err)
		return ExitError
	}

	switch cfg.Command {
	case cli.CmdHelp:
		fmt.Fprint(stdout, cli.UsageText())
		return ExitOK
	case cli.CmdVersion:
		fmt.Fprintln(stdout, cli.VersionText())
		return ExitOK
	case cli.CmdScan:
		return runScan(cfg, stdout, stderr)
	default:
		fmt.Fprintf(stderr, "error: unsupported command %q\n", cfg.Command)
		return ExitError
	}
}

func runScan(cfg cli.Config, stdout, stderr io.Writer) int {
	start := time.Now()

	colorEnabled := cfg.Format == cli.FormatText && ui.ShouldUseColor(stdout, cfg.NoColor)
	spinnerEnabled := colorEnabled && ui.IsTTY(stdout)
	spinner := ui.NewSpinner(stdout, "Inspecting project with 6 deterministic checks...", spinnerEnabled)
	spinner.Start()
	defer spinner.Stop()

	scanRes, err := scanner.Scan(cfg.TargetPath, scanner.Options{
		Excludes: cfg.Excludes,
	})
	if err != nil {
		spinner.Stop()
		fmt.Fprintf(stderr, "error: %v\n", err)
		return ExitError
	}

	proj := scanRes.Project
	proj.TechStacks = project.DetectStacks(proj.Files)

	reg := defaultRegistry()
	engRes := engine.New(reg).Run(context.Background(), proj)

	// Stop the spinner cleanly before writing any report output.
	spinner.Stop()

	allErrors := make([]model.ScanError, 0, len(scanRes.Errors)+len(engRes.Errors))
	allErrors = append(allErrors, scanRes.Errors...)
	allErrors = append(allErrors, engRes.Errors...)

	rep := report.Build(report.BuildInput{
		Version:      cli.Version,
		Target:       cfg.TargetPath,
		Project:      proj,
		MinSeverity:  cfg.MinSeverity,
		Duration:     time.Since(start),
		CheckResults: engRes.CheckResults,
		AllFindings:  engRes.Findings,
		Errors:       allErrors,
	})

	exitCode := computeExitCode(engRes.Findings)

	switch cfg.Format {
	case cli.FormatJSON:
		if err := report.WriteJSON(stdout, rep); err != nil {
			fmt.Fprintf(stderr, "error writing JSON report: %v\n", err)
			return ExitError
		}
	default:
		theme := ui.NewTheme(stdout, colorEnabled)
		if err := report.WriteText(stdout, rep, theme, exitCode); err != nil {
			fmt.Fprintf(stderr, "error writing text report: %v\n", err)
			return ExitError
		}
	}

	return exitCode
}

func defaultRegistry() *engine.Registry {
	reg := engine.NewRegistry()
	_ = reg.Register(
		secrets.New(),
		sql.New(),
		docker.New(),
		permissions.New(),
		configuration.New(),
		dependencies.New(),
	)
	return reg
}

func computeExitCode(findings []model.Finding) int {
	for _, f := range findings {
		if f.Severity == model.SeverityCritical || f.Severity == model.SeverityHigh {
			return ExitBlocked
		}
	}
	return ExitOK
}
