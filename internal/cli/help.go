package cli

import "fmt"

// Version is the current AlafGadget release version.
const Version = "0.1.0"

// VersionText returns the formatted version line.
func VersionText() string {
	return fmt.Sprintf("alafgadget v%s", Version)
}

// UsageText returns the formatted CLI help message.
func UsageText() string {
	return fmt.Sprintf(`alafgadget v%s — local rule-based security & configuration inspector

Usage:
  alafgadget scan [path] [flags]
  alafgadget version
  alafgadget help

Scan Flags:
  --format <text|json>                       Output format (default: text)
  -o, --output <file>                        Export scan report as JSON to a file
  --severity <critical|high|medium|low|info> Minimum severity to report (default: info)
  --exclude <pattern>                        Exclude path or glob (repeatable or comma-separated)
  --no-color                                 Disable ANSI colors and terminal spinner

Exit Codes:
  0  Scan completed with no CRITICAL or HIGH findings
  1  One or more CRITICAL or HIGH findings detected
  2  Invalid CLI usage or target directory could not be read
`, Version)
}
