package checks

import (
	"regexp"
	"strings"
)

// RedactedPlaceholder is the standard replacement text for masked secrets.
const RedactedPlaceholder = "[REDACTED]"

const maxEvidenceLen = 160

// knownTokenPrefixes lists non-sensitive provider prefixes preserved to aid triage
// while masking the secret body. Ordered longest-first so specific prefixes win.
var knownTokenPrefixes = []string{
	"github_pat_",
	"sk-proj-",
	"sk-ant-",
	"sk_live_",
	"sk_test_",
	"rk_live_",
	"rk_test_",
	"xoxb-",
	"xoxa-",
	"xoxp-",
	"xoxr-",
	"xoxs-",
	"ghp_",
	"gho_",
	"ghu_",
	"ghs_",
	"ghr_",
	"AKIA",
	"ASIA",
	"AIza",
	"sk-",
}

var (
	// Matches scheme://user:password@host in connection strings (greedy up to the final @ in authority).
	connStringRe = regexp.MustCompile(`([a-zA-Z][a-zA-Z0-9+.-]*://[^:/\s@]+:)([^\s/"'` + "`" + `]+)(@)`)
	// Matches PEM private key header blocks.
	privateKeyHeaderRe = regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----`)
)

// RedactSecret masks a secret value while preserving a recognized non-sensitive provider prefix.
// Unrecognized secrets (such as arbitrary passwords) are fully replaced with [REDACTED].
func RedactSecret(secret string) string {
	trimmed := strings.TrimSpace(secret)
	if trimmed == "" {
		return RedactedPlaceholder
	}

	for _, prefix := range knownTokenPrefixes {
		if strings.HasPrefix(trimmed, prefix) {
			return prefix + RedactedPlaceholder
		}
	}

	return RedactedPlaceholder
}

// RedactConnectionString replaces embedded passwords in URI connection strings with [REDACTED].
func RedactConnectionString(raw string) string {
	return connStringRe.ReplaceAllString(raw, `${1}`+RedactedPlaceholder+`${3}`)
}

// RedactPrivateKeyLine masks private key headers and ensures no key body leaks into evidence.
func RedactPrivateKeyLine(line string) string {
	trimmed := strings.TrimSpace(line)
	if m := privateKeyHeaderRe.FindString(trimmed); m != "" {
		return m + " " + RedactedPlaceholder
	}
	return RedactedPlaceholder
}

// RedactLineValue replaces all occurrences of secret in line with its redacted form
// and trims/truncates the resulting evidence string for clean reporting.
func RedactLineValue(line, secret string) string {
	out := strings.TrimSpace(line)
	if secret != "" {
		out = strings.ReplaceAll(out, secret, RedactSecret(secret))
	}
	out = RedactConnectionString(out)
	return TruncateEvidence(out)
}

// TruncateEvidence trims whitespace and caps evidence length to keep reports readable.
func TruncateEvidence(s string) string {
	s = strings.TrimSpace(s)
	if len(s) <= maxEvidenceLen {
		return s
	}
	return s[:maxEvidenceLen-3] + "..."
}
