// Package secrets implements Check 1 (Secrets Detection: AG-SEC-001 through AG-SEC-005).
package secrets

import (
	"context"
	"path"
	"regexp"
	"strings"

	"github.com/mtntasci/AlafGadget/internal/checks"
	"github.com/mtntasci/AlafGadget/internal/model"
	"github.com/mtntasci/AlafGadget/internal/scanner"
)

const checkID = "secrets"

// Check detects private keys, provider API tokens, embedded connection string passwords,
// hardcoded secret assignments, and unignored populated .env files.
type Check struct{}

// New creates a new Secrets Detection check.
func New() *Check {
	return &Check{}
}

// ID returns the unique identifier of this check.
func (c *Check) ID() string { return checkID }

// Name returns the human-readable name of this check.
func (c *Check) Name() string { return "Secrets Detection" }

type tokenPattern struct {
	name string
	re   *regexp.Regexp
}

var (
	// AG-SEC-001: Private key PEM headers.
	privateKeyRe = regexp.MustCompile(`-----BEGIN (?:(?:RSA|EC|OPENSSH|DSA|PGP|ENCRYPTED) )?PRIVATE KEY-----`)

	// AG-SEC-002: Known provider token formats.
	providerPatterns = []tokenPattern{
		{name: "AWS Access Key ID", re: regexp.MustCompile(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`)},
		{name: "GitHub token", re: regexp.MustCompile(`\b(?:gh[pousr]_[A-Za-z0-9_]{36,}|github_pat_[A-Za-z0-9_]{22,})\b`)},
		{name: "Stripe live key", re: regexp.MustCompile(`\b(?:sk_live_|rk_live_)[A-Za-z0-9]{16,}\b`)},
		{name: "Slack token", re: regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9-]{10,}\b`)},
		{name: "Anthropic API key", re: regexp.MustCompile(`\bsk-ant-[A-Za-z0-9_-]{20,}\b`)},
		{name: "OpenAI API key", re: regexp.MustCompile(`\b(?:sk-proj-[A-Za-z0-9_-]{20,}|sk-[A-Za-z0-9]{20,})\b`)},
		{name: "Google API key", re: regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{35}\b`)},
	}

	// AG-SEC-003: Connection strings with embedded passwords.
	connStringRe = regexp.MustCompile(`(?i)\b(?:postgres(?:ql)?|mysql|mariadb|mongodb(?:\+srv)?|redis|rediss|amqp|amqps|smtp|smtps)://[^:/\s@]+:([^\s/"'` + "`" + `]+)@[^\s/"'` + "`" + `]+`)

	// AG-SEC-004: Hardcoded secret/password assignments in code or configuration.
	hardcodedAssignRe = regexp.MustCompile(`(?i)(?:^|[\s,{(\[])(?:["']?[A-Za-z0-9_.-]*(?:password|passwd|secret|api[_-]?key|access[_-]?token|auth[_-]?token|private[_-]?key|client[_-]?secret|jwt[_-]?secret|signing[_-]?key)[A-Za-z0-9_.-]*["']?)\s*(?::=|=|:)\s*["']([^"'\r\n]{6,})["']`)

	// Unquoted .env style secret assignment (KEY=VALUE).
	envAssignRe = regexp.MustCompile(`^\s*([A-Za-z_][A-Za-z0-9_]*)\s*=\s*(.+?)\s*$`)

	// Safe dynamic lookups or template expressions that should not trigger AG-SEC-004.
	safeExprRe = regexp.MustCompile(`(?i)(?:os\.getenv|os\.lookupenv|process\.env|os\.environ|getenv\s*\(|env\[|\$\{[A-Za-z0-9_.-]+\}|\{\{[^}]+\}\})`)
)

// placeholderSubstrings lists common non-secret placeholder values ignored by AG-SEC-003 and AG-SEC-004.
var placeholderSubstrings = []string{
	"example",
	"changeme",
	"change_me",
	"change-me",
	"placeholder",
	"todo",
	"fixme",
	"dummy",
	"sample",
	"your_",
	"your-",
	"<password>",
	"<secret>",
	"<token>",
	"[redacted]",
	"redacted",
	"xxxxxx",
	"******",
}

// Run scans all non-binary project files for exposed secrets.
func (c *Check) Run(ctx context.Context, proj model.Project) checks.Result {
	var (
		findings []model.Finding
		errs     []model.ScanError
	)

	gitignoreRules := loadGitignoreRules(proj)

	for _, f := range proj.Files {
		if ctx.Err() != nil {
			break
		}
		if f.IsBinary {
			continue
		}

		// AG-SEC-005: Check for populated .env / .env.production files not excluded by .gitignore.
		isEnvCandidate := isSensitiveEnvFile(f.RelPath)
		envHasRealValue := false
		envFirstValueLine := 0

		err := scanner.StreamLines(f.AbsPath, func(lineNum int, line string) error {
			if ctx.Err() != nil {
				return scanner.ErrStopStreaming
			}

			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				return nil
			}

			if isEnvCandidate && !strings.HasPrefix(trimmed, "#") {
				if m := envAssignRe.FindStringSubmatch(trimmed); len(m) == 3 {
					val := strings.Trim(strings.TrimSpace(m[2]), `"'`)
					if val != "" && !isPlaceholderValue(val) {
						envHasRealValue = true
						if envFirstValueLine == 0 {
							envFirstValueLine = lineNum
						}
					}
				}
			}

			// AG-SEC-001: Private key block.
			if loc := privateKeyRe.FindStringIndex(line); loc != nil {
				findings = append(findings, model.Finding{
					CheckID:     checkID,
					RuleID:      "AG-SEC-001",
					Severity:    model.SeverityCritical,
					File:        f.RelPath,
					Line:        lineNum,
					Column:      loc[0] + 1,
					Title:       "Private key material detected",
					Description: "A PEM private key header was found in the repository. Private keys must never be committed to source control.",
					Evidence:    checks.RedactPrivateKeyLine(line),
				})
				return nil
			}

			// AG-SEC-002: Known provider API tokens.
			matchedToken := false
			for _, tp := range providerPatterns {
				if loc := tp.re.FindStringIndex(line); loc != nil {
					rawToken := line[loc[0]:loc[1]]
					findings = append(findings, model.Finding{
						CheckID:     checkID,
						RuleID:      "AG-SEC-002",
						Severity:    model.SeverityHigh,
						File:        f.RelPath,
						Line:        lineNum,
						Column:      loc[0] + 1,
						Title:       "Potential exposed " + tp.name,
						Description: "A known provider secret token pattern was detected in source code.",
						Evidence:    checks.RedactLineValue(line, rawToken),
					})
					matchedToken = true
					break
				}
			}
			if matchedToken {
				return nil
			}

			// AG-SEC-003: Connection string with embedded password.
			if loc := connStringRe.FindStringSubmatchIndex(line); loc != nil {
				password := line[loc[2]:loc[3]]
				if !isPlaceholderValue(password) && !safeExprRe.MatchString(password) {
					findings = append(findings, model.Finding{
						CheckID:     checkID,
						RuleID:      "AG-SEC-003",
						Severity:    model.SeverityHigh,
						File:        f.RelPath,
						Line:        lineNum,
						Column:      loc[0] + 1,
						Title:       "Embedded password in connection string",
						Description: "A database or service connection URI contains a hardcoded password.",
						Evidence:    checks.TruncateEvidence(checks.RedactConnectionString(line)),
					})
					return nil
				}
			}

			// AG-SEC-004: Hardcoded password or secret assignment.
			if !isCommentLine(trimmed) && !safeExprRe.MatchString(line) {
				if loc := hardcodedAssignRe.FindStringSubmatchIndex(line); loc != nil {
					val := line[loc[2]:loc[3]]
					if !isPlaceholderValue(val) {
						findings = append(findings, model.Finding{
							CheckID:     checkID,
							RuleID:      "AG-SEC-004",
							Severity:    model.SeverityMedium,
							File:        f.RelPath,
							Line:        lineNum,
							Column:      loc[0] + 1,
							Title:       "Hardcoded secret or password assignment",
							Description: "A sensitive variable or configuration key appears to be assigned a static secret value.",
							Evidence:    checks.RedactLineValue(line, val),
						})
					}
				}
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
			continue
		}

		if isEnvCandidate && envHasRealValue && !isGitignored(f.RelPath, gitignoreRules) {
			findings = append(findings, model.Finding{
				CheckID:     checkID,
				RuleID:      "AG-SEC-005",
				Severity:    model.SeverityMedium,
				File:        f.RelPath,
				Line:        envFirstValueLine,
				Column:      1,
				Title:       "Populated environment file not ignored by .gitignore",
				Description: "An environment file containing non-placeholder values is present and not excluded in .gitignore.",
				Evidence:    f.RelPath + " (contains populated environment variables)",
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

func isPlaceholderValue(val string) bool {
	trimmed := strings.TrimSpace(val)
	if trimmed == "" {
		return true
	}
	lower := strings.ToLower(trimmed)

	// Environment variable references or template markers.
	if strings.HasPrefix(trimmed, "$") ||
		(strings.HasPrefix(trimmed, "<") && strings.HasSuffix(trimmed, ">")) ||
		(strings.HasPrefix(trimmed, "{{") && strings.HasSuffix(trimmed, "}}")) {
		return true
	}

	switch lower {
	case "true", "false", "null", "none", "nil", "password", "secret", "token", "apikey", "api_key", "test", "fake", "localhost":
		return true
	}

	for _, sub := range placeholderSubstrings {
		if strings.Contains(lower, sub) {
			return true
		}
	}

	return false
}

func isSensitiveEnvFile(relPath string) bool {
	base := strings.ToLower(path.Base(relPath))
	if base == ".env" || base == ".env.production" || base == ".env.prod" || base == ".env.local" || base == ".env.staging" {
		return true
	}
	return false
}

func loadGitignoreRules(proj model.Project) []string {
	entry, ok := proj.FileIndex[".gitignore"]
	if !ok {
		return nil
	}

	var rules []string
	_ = scanner.StreamLines(entry.AbsPath, func(_ int, line string) error {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "!") {
			return nil
		}
		trimmed = strings.TrimPrefix(trimmed, "/")
		rules = append(rules, trimmed)
		return nil
	})
	return rules
}

func isGitignored(relPath string, rules []string) bool {
	base := path.Base(relPath)
	for _, rule := range rules {
		if rule == relPath || rule == base {
			return true
		}
		if matched, err := path.Match(rule, relPath); err == nil && matched {
			return true
		}
		if matched, err := path.Match(rule, base); err == nil && matched {
			return true
		}
	}
	return false
}
