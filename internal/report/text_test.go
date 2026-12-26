package report

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/mtntasci/AlafGadget/internal/checks"
	"github.com/mtntasci/AlafGadget/internal/model"
	"github.com/mtntasci/AlafGadget/internal/ui"
)

func TestWriteTextCleanFailAndUnknownReports(t *testing.T) {
	// 1. Clean PASS report with no color.
	var passBuf bytes.Buffer
	passRep := Build(BuildInput{
		Version:      "0.1.0",
		Target:       "./clean-app",
		Project:      model.Project{Name: "clean-app", TechStacks: []string{"go", "docker"}, Files: make([]model.FileEntry, 5)},
		MinSeverity:  model.SeverityInfo,
		Duration:     12 * time.Millisecond,
		CheckResults: []checks.Result{{CheckID: "secrets", Status: model.StatusPass}},
	})
	if err := WriteText(&passBuf, passRep, ui.NewTheme(&passBuf, false), 0); err != nil {
		t.Fatalf("WriteText PASS failed: %v", err)
	}
	passOut := passBuf.String()
	if strings.Contains(passOut, "\x1b[") {
		t.Errorf("no-color PASS output should not contain ANSI codes")
	}
	for _, want := range []string{"Scan Context", "Go · Docker", "PASSED (Exit 0)", "No findings"} {
		if !strings.Contains(passOut, want) {
			t.Errorf("PASS output missing %q:\n%s", want, passOut)
		}
	}

	// 2. FAIL + UNKNOWN report with findings and scan errors.
	var failBuf bytes.Buffer
	failRep := Build(BuildInput{
		Version:     "0.1.0",
		Target:      "./vuln-app",
		Project:     model.Project{Name: "vuln-app", TechStacks: []string{"nodejs"}, Files: make([]model.FileEntry, 8)},
		MinSeverity: model.SeverityInfo,
		Duration:    25 * time.Millisecond,
		CheckResults: []checks.Result{
			{CheckID: "secrets", Status: model.StatusFail},
			{CheckID: "sql", Status: model.StatusUnknown},
		},
		AllFindings: []model.Finding{
			{
				CheckID:     "secrets",
				RuleID:      "AG-SEC-002",
				Severity:    model.SeverityHigh,
				File:        "config/app.js",
				Line:        12,
				Column:      5,
				Title:       "Potential exposed API key",
				Description: "Token pattern detected.",
				Evidence:    `const k = "sk_live_[REDACTED]"`,
			},
		},
		Errors: []model.ScanError{
			{CheckID: "sql", File: "broken.go", Phase: "check", Message: "syntax error"},
		},
	})
	if err := WriteText(&failBuf, failRep, ui.NewTheme(&failBuf, false), 1); err != nil {
		t.Fatalf("WriteText FAIL failed: %v", err)
	}
	failOut := failBuf.String()
	for _, want := range []string{
		"AG-SEC-002",
		"config/app.js:12:5",
		"sk_live_[REDACTED]",
		"Scan Errors / Unknown (1)",
		"broken.go: syntax error",
		"BLOCKED (Exit 1)",
	} {
		if !strings.Contains(failOut, want) {
			t.Errorf("FAIL output missing %q:\n%s", want, failOut)
		}
	}
}
