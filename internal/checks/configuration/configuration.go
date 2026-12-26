// Package configuration implements Check 5 (Configuration Security: AG-CFG-001 through AG-CFG-004).
package configuration

import (
	"context"
	"path"
	"regexp"
	"strings"

	"github.com/mtntasci/AlafGadget/internal/checks"
	"github.com/mtntasci/AlafGadget/internal/model"
	"github.com/mtntasci/AlafGadget/internal/scanner"
)

const checkID = "configuration"

// Check detects insecure TLS settings, enabled debug flags, permissive wildcard CORS,
// and well-known default credentials across configuration and source files.
type Check struct{}

// New creates a new Configuration Security check.
func New() *Check {
	return &Check{}
}

// ID returns the unique identifier of this check.
func (c *Check) ID() string { return checkID }

// Name returns the human-readable name of this check.
func (c *Check) Name() string { return "Configuration Security" }

var (
	// AG-CFG-001: Disabled TLS verification patterns.
	tlsDisableRe = regexp.MustCompile(`(?i)(?:\bInsecureSkipVerify\s*:\s*true\b|\bNODE_TLS_REJECT_UNAUTHORIZED\s*[:=]\s*["']?0["']?|\brejectUnauthorized\s*:\s*false\b|\bverify\s*=\s*False\b|\bsslmode\s*=\s*disable\b)`)

	// AG-CFG-002: Debug mode enabled in configuration or environment files.
	debugEnabledRe = regexp.MustCompile(`(?i)(?:^|[\s,{])["']?(?:APP_DEBUG|DEBUG|FLASK_DEBUG|DJANGO_DEBUG)["']?\s*[:=]\s*["']?(?:true|1)["']?(?:\s*[,}]|\s*$|\s*#)`)

	// AG-CFG-003: Permissive wildcard CORS configuration.
	corsWildcardRe = regexp.MustCompile(`(?i)(?:Access-Control-Allow-Origin["']?\s*[:=,]\s*["']\*["']|Access-Control-Allow-Origin\s*:\s*\*(?:\s|$)|(?:allowed_?origins|allow_?origins|cors_?origins?|cors_?allow_?origin)["']?\s*[:=]\s*\[?\s*["']\*["'])`)

	// AG-CFG-004: Well-known default credential pairs, constructed programmatically to avoid self-matching.
	defaultCredsRe = buildDefaultCredsRegex()
)

func buildDefaultCredsRegex() *regexp.Regexp {
	pairs := [][2]string{
		{"admin", "admin"},
		{"root", "root"},
		{"postgres", "postgres"},
		{"guest", "guest"},
		{"admin", "password"},
		{"admin", "123456"},
		{"user", "password"},
	}
	parts := make([]string, 0, len(pairs))
	for _, p := range pairs {
		parts = append(parts, p[0]+`:`+p[1])
	}
	return regexp.MustCompile(`(?i)\b(?:` + strings.Join(parts, "|") + `)\b`)
}

// skippedDocExts lists prose/documentation extensions excluded from config checks.
var skippedDocExts = map[string]bool{
	".md":  true,
	".rst": true,
	".txt": true,
}

// Run inspects non-binary project files for configuration security issues.
func (c *Check) Run(ctx context.Context, proj model.Project) checks.Result {
	var (
		findings []model.Finding
		errs     []model.ScanError
	)

	for _, f := range proj.Files {
		if ctx.Err() != nil {
			break
		}
		if f.IsBinary {
			continue
		}

		ext := strings.ToLower(path.Ext(f.RelPath))
		if skippedDocExts[ext] {
			continue
		}

		err := scanner.StreamLines(f.AbsPath, func(lineNum int, line string) error {
			if ctx.Err() != nil {
				return scanner.ErrStopStreaming
			}

			trimmed := strings.TrimSpace(line)
			if trimmed == "" || isCommentLine(trimmed) {
				return nil
			}

			// AG-CFG-001: TLS verification disabled.
			if loc := tlsDisableRe.FindStringIndex(line); loc != nil {
				findings = append(findings, model.Finding{
					CheckID:     checkID,
					RuleID:      "AG-CFG-001",
					Severity:    model.SeverityHigh,
					File:        f.RelPath,
					Line:        lineNum,
					Column:      loc[0] + 1,
					Title:       "TLS certificate verification disabled",
					Description: "Disabling TLS verification exposes connections to man-in-the-middle attacks.",
					Evidence:    checks.TruncateEvidence(checks.RedactConnectionString(line)),
				})
			}

			// AG-CFG-002: Debug mode enabled.
			if loc := debugEnabledRe.FindStringIndex(line); loc != nil {
				findings = append(findings, model.Finding{
					CheckID:     checkID,
					RuleID:      "AG-CFG-002",
					Severity:    model.SeverityMedium,
					File:        f.RelPath,
					Line:        lineNum,
					Column:      loc[0] + 1,
					Title:       "Debug mode enabled in configuration",
					Description: "Leaving debug mode enabled can expose stack traces, internal state, and sensitive variables.",
					Evidence:    checks.TruncateEvidence(line),
				})
			}

			// AG-CFG-003: Wildcard CORS configuration.
			if loc := corsWildcardRe.FindStringIndex(line); loc != nil {
				findings = append(findings, model.Finding{
					CheckID:     checkID,
					RuleID:      "AG-CFG-003",
					Severity:    model.SeverityMedium,
					File:        f.RelPath,
					Line:        lineNum,
					Column:      loc[0] + 1,
					Title:       "Permissive wildcard CORS policy",
					Description: "Allowing all origins (*) in CORS weakens cross-origin isolation, especially when credentials are enabled.",
					Evidence:    checks.TruncateEvidence(line),
				})
			}

			// AG-CFG-004: Default credentials in configuration.
			if loc := defaultCredsRe.FindStringIndex(line); loc != nil {
				matched := line[loc[0]:loc[1]]
				redacted := strings.ReplaceAll(strings.TrimSpace(line), matched, checks.RedactedPlaceholder)
				findings = append(findings, model.Finding{
					CheckID:     checkID,
					RuleID:      "AG-CFG-004",
					Severity:    model.SeverityHigh,
					File:        f.RelPath,
					Line:        lineNum,
					Column:      loc[0] + 1,
					Title:       "Default credentials detected in configuration",
					Description: "Well-known default username/password pairs must be replaced with unique, rotated secrets.",
					Evidence:    checks.TruncateEvidence(redacted),
				})
			}

			return nil
		})
		if err != nil {
			errs = append(errs, model.ScanError{
				CheckID: checkID,
				File:    f.RelPath,
				Phase:   "check",
				Message: err.Error(),
			})
		}
	}

	return checks.NewResult(checkID, findings, errs)
}

func isCommentLine(trimmed string) bool {
	return strings.HasPrefix(trimmed, "//") ||
		strings.HasPrefix(trimmed, "#") ||
		strings.HasPrefix(trimmed, "/*") ||
		strings.HasPrefix(trimmed, "*")
}
