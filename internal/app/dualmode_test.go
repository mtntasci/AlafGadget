package app

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/mtntasci/AlafGadget/internal/report"
)

func TestHeadlessJSONModeStrictZeroANSIAndExitCodes(t *testing.T) {
	// Clean project -> Exit 0, pure JSON, zero ANSI sequences.
	cleanDir := t.TempDir()
	writeFile(t, cleanDir, "hello.go", "package hello\nfunc Hi() string { return \"hi\" }\n")

	var stdout, stderr bytes.Buffer
	code := RunWithIO([]string{"scan", cleanDir, "--format", "json"}, &stdout, &stderr)
	if code != ExitOK {
		t.Fatalf("clean headless JSON exit code = %d, want 0 (stderr=%s)", code, stderr.String())
	}
	if strings.Contains(stdout.String(), "\x1b[") {
		t.Fatalf("headless JSON output leaked ANSI escape sequences")
	}

	var rep report.Report
	if err := json.Unmarshal(stdout.Bytes(), &rep); err != nil {
		t.Fatalf("headless JSON failed to decode: %v", err)
	}
	if rep.Summary.ChecksExecuted != 6 || rep.Summary.TotalFindings != 0 {
		t.Errorf("unexpected clean report summary: %+v", rep.Summary)
	}

	// Vulnerable project -> Exit 1, pure JSON, zero ANSI sequences.
	vulnDir := t.TempDir()
	writeFile(t, vulnDir, "docker-compose.yml", "services:\n  app:\n    image: alpine:3.20\n    privileged: true\n")

	stdout.Reset()
	stderr.Reset()
	code = RunWithIO([]string{"scan", vulnDir, "--format", "json"}, &stdout, &stderr)
	if code != ExitBlocked {
		t.Fatalf("vulnerable headless JSON exit code = %d, want 1", code)
	}
	if strings.Contains(stdout.String(), "\x1b[") {
		t.Fatalf("vulnerable headless JSON output leaked ANSI escape sequences")
	}

	var vulnRep report.Report
	if err := json.Unmarshal(stdout.Bytes(), &vulnRep); err != nil {
		t.Fatalf("vulnerable JSON failed to decode: %v", err)
	}
	if vulnRep.Summary.Critical < 1 {
		t.Errorf("expected at least 1 critical finding, got %+v", vulnRep.Summary)
	}
}
