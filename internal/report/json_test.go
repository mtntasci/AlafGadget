package report

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mtntasci/AlafGadget/internal/checks"
	"github.com/mtntasci/AlafGadget/internal/model"
)

func TestBuildAndWriteJSONWithSeverityFilter(t *testing.T) {
	allFindings := []model.Finding{
		{
			CheckID:     "secrets",
			RuleID:      "AG-SEC-002",
			Severity:    model.SeverityHigh,
			File:        "config/settings.go",
			Line:        24,
			Column:      12,
			Title:       "Potential exposed API key",
			Description: "Token detected.",
			Evidence:    `apiKey := "sk_live_[REDACTED]"`,
		},
		{
			CheckID:  "configuration",
			RuleID:   "AG-CFG-002",
			Severity: model.SeverityMedium,
			File:     "config/app.yaml",
			Line:     3,
			Column:   1,
			Title:    "Debug enabled",
		},
		{
			CheckID:  "docker",
			RuleID:   "AG-DOC-004",
			Severity: model.SeverityLow,
			File:     "Dockerfile",
			Line:     7,
			Column:   1,
			Title:    "SSH exposed",
		},
	}

	rep := Build(BuildInput{
		Version:     "0.1.0",
		Target:      "./demo",
		Project:     model.Project{Name: "demo", Files: make([]model.FileEntry, 12)},
		MinSeverity: model.SeverityHigh,
		Duration:    38 * time.Millisecond,
		CheckResults: []checks.Result{
			{CheckID: "secrets", Status: model.StatusFail},
			{CheckID: "sql", Status: model.StatusPass},
			{CheckID: "permissions", Status: model.StatusUnknown},
		},
		AllFindings: allFindings,
		Errors: []model.ScanError{
			{CheckID: "permissions", File: "restricted.cfg", Phase: "check", Message: "permission denied"},
		},
	})

	var buf bytes.Buffer
	if err := WriteJSON(&buf, rep); err != nil {
		t.Fatalf("WriteJSON failed: %v", err)
	}

	raw := buf.String()
	if strings.Contains(raw, "\x1b[") {
		t.Fatalf("JSON output must not contain ANSI escape sequences")
	}

	var decoded Report
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("invalid JSON output: %v\n%s", err, raw)
	}

	if decoded.Tool != "alafgadget" || decoded.Version != "0.1.0" || decoded.Project != "demo" {
		t.Errorf("unexpected header fields: %+v", decoded)
	}
	if decoded.Status != model.StatusFail || decoded.MinSeverity != model.SeverityHigh {
		t.Errorf("unexpected status/min_severity: %s / %s", decoded.Status, decoded.MinSeverity)
	}
	if len(decoded.Findings) != 1 || decoded.Findings[0].Severity != model.SeverityHigh {
		t.Errorf("expected 1 high finding after filter, got %+v", decoded.Findings)
	}
	if decoded.Summary.TotalFindings != 1 || decoded.Summary.FilteredOut != 2 {
		t.Errorf("summary total/filtered = %d/%d, want 1/2", decoded.Summary.TotalFindings, decoded.Summary.FilteredOut)
	}
	if decoded.Summary.ChecksPassed != 1 || decoded.Summary.ChecksFailed != 1 || decoded.Summary.ChecksUnknown != 1 {
		t.Errorf("unexpected check counts: %+v", decoded.Summary)
	}
	if decoded.Summary.ErrorCount != 1 || len(decoded.Errors) != 1 {
		t.Errorf("expected 1 error, got summary=%d len=%d", decoded.Summary.ErrorCount, len(decoded.Errors))
	}
}

func TestWriteJSONFileCreatesDirsAndValidJSON(t *testing.T) {
	outPath := filepath.Join(t.TempDir(), "nested", "scan-report.json")
	rep := Build(BuildInput{
		Version:      "0.1.0",
		Target:       ".",
		Project:      model.Project{Name: "demo"},
		MinSeverity:  model.SeverityInfo,
		Duration:     10 * time.Millisecond,
		CheckResults: []checks.Result{{CheckID: "secrets", Status: model.StatusPass}},
	})

	if err := WriteJSONFile(outPath, rep); err != nil {
		t.Fatalf("WriteJSONFile failed: %v", err)
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read exported JSON file: %v", err)
	}

	var decoded Report
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("exported file is not valid JSON: %v", err)
	}
	if decoded.Project != "demo" || decoded.Status != model.StatusPass {
		t.Errorf("unexpected decoded report: %+v", decoded)
	}
}
