// Package permissions implements Check 4 (Platform-Aware File Permissions: AG-PRM-001 through AG-PRM-004).
package permissions

import (
	"context"
	"fmt"
	"path"
	"runtime"
	"strings"

	"github.com/mtntasci/AlafGadget/internal/checks"
	"github.com/mtntasci/AlafGadget/internal/model"
)

const checkID = "permissions"

// Check inspects Unix file permission bits for overly permissive keys, secrets,
// world-writable files, and non-script files with executable bits.
// On Windows, Unix mode checks are skipped and the check passes cleanly.
type Check struct {
	goos string
}

// New creates a new File Permissions check using the current runtime OS.
func New() *Check {
	return &Check{goos: runtime.GOOS}
}

// ID returns the unique identifier of this check.
func (c *Check) ID() string { return checkID }

// Name returns the human-readable name of this check.
func (c *Check) Name() string { return "File Permissions" }

var nonExecutableExts = map[string]bool{
	".json": true,
	".yaml": true,
	".yml":  true,
	".md":   true,
	".go":   true,
	".sql":  true,
	".env":  true,
	".toml": true,
	".txt":  true,
	".xml":  true,
}

// Run evaluates permission bits on all discovered files (including binaries).
func (c *Check) Run(ctx context.Context, proj model.Project) checks.Result {
	if c.goos == "windows" {
		return checks.NewResult(checkID, nil, nil)
	}

	var findings []model.Finding

	for _, f := range proj.Files {
		if ctx.Err() != nil {
			break
		}

		perm := f.Mode.Perm()
		modeStr := fmt.Sprintf("%04o", perm)
		base := path.Base(f.RelPath)
		lowerBase := strings.ToLower(base)
		ext := strings.ToLower(path.Ext(lowerBase))

		// AG-PRM-001: Private key files accessible to group or others.
		if isPrivateKeyFile(lowerBase, ext) && (perm&0o077 != 0) {
			findings = append(findings, model.Finding{
				CheckID:     checkID,
				RuleID:      "AG-PRM-001",
				Severity:    model.SeverityCritical,
				File:        f.RelPath,
				Line:        1,
				Column:      1,
				Title:       "Private key file has overly permissive permissions",
				Description: "Private key files should restrict access to the owner only (chmod 0600).",
				Evidence:    fmt.Sprintf("mode %s (%s)", modeStr, f.Mode.String()),
			})
		}

		// AG-PRM-002: Sensitive configuration files readable/writable by others.
		if isSensitiveConfigFile(lowerBase) && (perm&0o007 != 0) {
			findings = append(findings, model.Finding{
				CheckID:     checkID,
				RuleID:      "AG-PRM-002",
				Severity:    model.SeverityHigh,
				File:        f.RelPath,
				Line:        1,
				Column:      1,
				Title:       "Sensitive configuration file is world-accessible",
				Description: "Sensitive environment or credential files should not grant permissions to other users (chmod 0600 or 0640).",
				Evidence:    fmt.Sprintf("mode %s (%s)", modeStr, f.Mode.String()),
			})
		}

		// AG-PRM-003: World-writable file anywhere in the project.
		if perm&0o002 != 0 {
			findings = append(findings, model.Finding{
				CheckID:     checkID,
				RuleID:      "AG-PRM-003",
				Severity:    model.SeverityHigh,
				File:        f.RelPath,
				Line:        1,
				Column:      1,
				Title:       "File is world-writable",
				Description: "World-writable files can be modified by any local user. Remove the other-write permission bit.",
				Evidence:    fmt.Sprintf("mode %s (%s)", modeStr, f.Mode.String()),
			})
		}

		// AG-PRM-004: Unnecessary executable bit on non-script source or data files.
		if (nonExecutableExts[ext] || lowerBase == ".env") && (perm&0o111 != 0) {
			findings = append(findings, model.Finding{
				CheckID:     checkID,
				RuleID:      "AG-PRM-004",
				Severity:    model.SeverityLow,
				File:        f.RelPath,
				Line:        1,
				Column:      1,
				Title:       "Unnecessary execute permission on non-script file",
				Description: "Source and data files should not have executable permission bits set.",
				Evidence:    fmt.Sprintf("mode %s (%s)", modeStr, f.Mode.String()),
			})
		}
	}

	return checks.NewResult(checkID, findings, nil)
}

func isPrivateKeyFile(lowerBase, ext string) bool {
	if ext == ".pem" || ext == ".key" || ext == ".p12" || ext == ".pfx" {
		return true
	}
	return lowerBase == "id_rsa" || lowerBase == "id_ed25519" || lowerBase == "id_ecdsa" || lowerBase == "id_dsa"
}

func isSensitiveConfigFile(lowerBase string) bool {
	if lowerBase == ".env.example" || lowerBase == ".env.sample" || lowerBase == ".env.template" {
		return false
	}
	return lowerBase == ".env" ||
		strings.HasPrefix(lowerBase, ".env.") ||
		strings.Contains(lowerBase, "secret") ||
		strings.Contains(lowerBase, "credentials")
}
