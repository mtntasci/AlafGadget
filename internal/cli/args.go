// Package cli implements position-independent argument parsing and help output for AlafGadget.
package cli

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/mtntasci/AlafGadget/internal/model"
)

// Command identifies the requested CLI action.
type Command string

const (
	CmdScan    Command = "scan"
	CmdVersion Command = "version"
	CmdHelp    Command = "help"
)

// Format identifies the report output format.
type Format string

const (
	FormatText Format = "text"
	FormatJSON Format = "json"
)

// Config holds the parsed CLI command and options.
type Config struct {
	Command     Command
	TargetPath  string
	Format      Format
	OutputPath  string
	MinSeverity model.Severity
	NoColor     bool
	Excludes    []string
}

// sliceFlag implements flag.Value for repeatable and comma-separated --exclude flags.
type sliceFlag []string

func (s *sliceFlag) String() string {
	return strings.Join(*s, ",")
}

func (s *sliceFlag) Set(val string) error {
	for _, part := range strings.Split(val, ",") {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			*s = append(*s, trimmed)
		}
	}
	return nil
}

// valueFlags lists scan flags that consume the following argument when not passed as --flag=value.
var valueFlags = map[string]bool{
	"-format":    true,
	"--format":   true,
	"-output":    true,
	"--output":   true,
	"-o":         true,
	"--o":        true,
	"-severity":  true,
	"--severity": true,
	"-exclude":   true,
	"--exclude":  true,
}

// Parse parses raw CLI arguments (typically os.Args[1:]) into a validated Config.
func Parse(args []string) (Config, error) {
	if len(args) == 0 {
		return Config{Command: CmdHelp}, nil
	}

	switch args[0] {
	case "help", "-h", "--help":
		return Config{Command: CmdHelp}, nil
	case "version", "-v", "--version":
		return Config{Command: CmdVersion}, nil
	case "scan":
		return parseScanArgs(args[1:])
	default:
		return Config{}, fmt.Errorf("unknown command %q (expected: scan, version, help)", args[0])
	}
}

func parseScanArgs(raw []string) (Config, error) {
	// Support `alafgadget scan --help` cleanly.
	for _, a := range raw {
		if a == "-h" || a == "--help" {
			return Config{Command: CmdHelp}, nil
		}
	}

	reordered := reorderFlagsFirst(raw)

	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var (
		formatStr   string
		outputPath  string
		severityStr string
		noColor     bool
		excludes    sliceFlag
	)

	fs.StringVar(&formatStr, "format", string(FormatText), "output format (text|json)")
	fs.StringVar(&outputPath, "output", "", "export scan report as JSON to file")
	fs.StringVar(&outputPath, "o", "", "export scan report as JSON to file (shorthand)")
	fs.StringVar(&severityStr, "severity", string(model.SeverityInfo), "minimum severity (critical|high|medium|low|info)")
	fs.BoolVar(&noColor, "no-color", false, "disable ANSI colors")
	fs.Var(&excludes, "exclude", "exclude path or glob pattern (repeatable or comma-separated)")

	if err := fs.Parse(reordered); err != nil {
		return Config{}, fmt.Errorf("invalid scan arguments: %w", err)
	}

	var format Format
	switch strings.ToLower(strings.TrimSpace(formatStr)) {
	case string(FormatText):
		format = FormatText
	case string(FormatJSON):
		format = FormatJSON
	default:
		return Config{}, fmt.Errorf("invalid --format %q: expected text or json", formatStr)
	}

	minSev, err := model.ParseSeverity(severityStr)
	if err != nil {
		return Config{}, fmt.Errorf("invalid --severity: %w", err)
	}

	posArgs := fs.Args()
	if len(posArgs) > 1 {
		return Config{}, fmt.Errorf("expected at most one target path, got %d (%s)", len(posArgs), strings.Join(posArgs, ", "))
	}

	target := "."
	if len(posArgs) == 1 && strings.TrimSpace(posArgs[0]) != "" {
		target = posArgs[0]
	}

	return Config{
		Command:     CmdScan,
		TargetPath:  target,
		Format:      format,
		OutputPath:  strings.TrimSpace(outputPath),
		MinSeverity: minSev,
		NoColor:     noColor,
		Excludes:    []string(excludes),
	}, nil
}

// reorderFlagsFirst moves flags and their values ahead of positional arguments so that
// Go's stdlib flag.FlagSet parses both `scan . --format json` and `scan --format json .`.
func reorderFlagsFirst(args []string) []string {
	flags := make([]string, 0, len(args))
	positionals := make([]string, 0, 1)

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			positionals = append(positionals, args[i+1:]...)
			break
		}
		if strings.HasPrefix(arg, "-") && arg != "-" {
			flags = append(flags, arg)
			if !strings.Contains(arg, "=") && valueFlags[arg] && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
			continue
		}
		positionals = append(positionals, arg)
	}

	return append(flags, positionals...)
}
