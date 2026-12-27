// Package app orchestrates the dual-mode AlafGadget entrypoint:
//   - Argument-less interactive TTY -> standalone Bubble Tea TUI app
//   - Arguments provided (or non-TTY) -> headless CLI / AI agent mode with 0/1/2 exit codes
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
	"github.com/mtntasci/AlafGadget/internal/terminal"
	"github.com/mtntasci/AlafGadget/internal/ui"
)

const (
	ExitOK      = 0
	ExitBlocked = 1
	ExitError   = 2
)

// ioConfig allows tests to override TTY detection and interactive app execution cleanly.
type ioConfig struct {
	stdin     io.Reader
	stdout    io.Writer
	stderr    io.Writer
	isTTY     func(stdin io.Reader, stdout io.Writer) bool
	runTUIApp func(cfg terminal.AppConfig) error
}

// Run executes AlafGadget using standard OS streams and returns the process exit code.
func Run(args []string) int {
	return runWithConfig(args, ioConfig{
		stdin:  os.Stdin,
		stdout: os.Stdout,
		stderr: os.Stderr,
		isTTY: func(stdin io.Reader, stdout io.Writer) bool {
			return isReaderTTY(stdin) && ui.IsTTY(stdout)
		},
		runTUIApp: terminal.RunApp,
	})
}

// RunWithIO executes AlafGadget in headless mode with explicit output streams for testing.
func RunWithIO(args []string, stdout, stderr io.Writer) int {
	return runWithConfig(args, ioConfig{
		stdin:  nil,
		stdout: stdout,
		stderr: stderr,
		isTTY: func(stdin io.Reader, stdout io.Writer) bool {
			return isReaderTTY(stdin) && ui.IsTTY(stdout)
		},
		runTUIApp: terminal.RunApp,
	})
}

func runWithConfig(args []string, ioCfg ioConfig) int {
	// Dual-mode routing: argument-less interactive TTY launches the standalone TUI application.
	if len(args) == 0 {
		if ioCfg.isTTY != nil && ioCfg.isTTY(ioCfg.stdin, ioCfg.stdout) {
			wd, err := os.Getwd()
			if err != nil {
				wd = "."
			}
			if err := ioCfg.runTUIApp(terminal.AppConfig{
				Version: cli.Version,
				WorkDir: wd,
				Stdout:  ioCfg.stdout,
				Stderr:  ioCfg.stderr,
			}); err != nil {
				fmt.Fprintf(ioCfg.stderr, "error: %v\n", err)
				return ExitError
			}
			return ExitOK
		}

		// Non-TTY environment (e.g. CI pipeline): print usage cleanly and exit without hanging.
		fmt.Fprint(ioCfg.stdout, cli.UsageText())
		return ExitOK
	}

	cfg, err := cli.Parse(args)
	if err != nil {
		fmt.Fprintf(ioCfg.stderr, "error: %v\n\n%s", err, cli.UsageText())
		return ExitError
	}

	switch cfg.Command {
	case cli.CmdHelp:
		fmt.Fprint(ioCfg.stdout, cli.UsageText())
		return ExitOK
	case cli.CmdVersion:
		fmt.Fprintln(ioCfg.stdout, cli.VersionText())
		return ExitOK
	case cli.CmdScan:
		return runScan(cfg, ioCfg.stdout, ioCfg.stderr)
	default:
		fmt.Fprintf(ioCfg.stderr, "error: unsupported command %q\n\n%s", cfg.Command, cli.UsageText())
		return ExitError
	}
}

func isReaderTTY(r io.Reader) bool {
	f, ok := r.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}

func runScan(cfg cli.Config, stdout, stderr io.Writer) int {
	start := time.Now()

	colorEnabled := cfg.Format == cli.FormatText && ui.ShouldUseColor(stdout, cfg.NoColor)
	spinnerEnabled := colorEnabled && ui.IsTTY(stdout)
	spinner := ui.NewSpinner(stdout, "Inspecting project with 6 rule-based checks...", spinnerEnabled)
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

	reg := DefaultRegistry()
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

	if cfg.OutputPath != "" {
		if err := report.WriteJSONFile(cfg.OutputPath, rep); err != nil {
			fmt.Fprintf(stderr, "error writing JSON report file: %v\n", err)
			return ExitError
		}
	}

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
		if cfg.OutputPath != "" {
			fmt.Fprintf(stdout, "  JSON report exported to: %s\n", cfg.OutputPath)
		}
	}

	return exitCode
}

// DefaultRegistry returns a Registry populated with all 6 core AlafGadget security checks.
func DefaultRegistry() *engine.Registry {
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
