package app

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mtntasci/AlafGadget/internal/model"
	"github.com/mtntasci/AlafGadget/internal/report"
	"github.com/mtntasci/AlafGadget/internal/terminal"
)

func TestAppEndToEndExitCodesAndFormats(t *testing.T) {
	// 1. Exit 0 on a clean project (text mode).
	cleanDir := t.TempDir()
	writeFile(t, cleanDir, "main.go", "package main\nfunc main() {}\n")

	var stdout, stderr bytes.Buffer
	code := RunWithIO([]string{"scan", cleanDir, "--no-color"}, &stdout, &stderr)
	if code != ExitOK {
		t.Fatalf("clean project exit code = %d, want 0 (stderr=%s, stdout=%s)", code, stderr.String(), stdout.String())
	}
	if !strings.Contains(stdout.String(), "PASSED (Exit 0)") {
		t.Errorf("expected PASSED verdict in text output:\n%s", stdout.String())
	}

	// 2. Exit 1 on a vulnerable project (JSON mode, flags before and after path).
	vulnDir := t.TempDir()
	writeFile(t, vulnDir, "db.go",
		"package vuln\n"+
			"import \"database/sql\"\n"+
			"func q(db *sql.DB, id string) { _, _ = db.Query(\"SELECT * FROM users WHERE id = \" + id) }\n",
	)

	stdout.Reset()
	stderr.Reset()
	code = RunWithIO([]string{"scan", vulnDir, "--format", "json"}, &stdout, &stderr)
	if code != ExitBlocked {
		t.Fatalf("vulnerable project exit code = %d, want 1 (stderr=%s, stdout=%s)", code, stderr.String(), stdout.String())
	}

	var decoded report.Report
	if err := json.Unmarshal(stdout.Bytes(), &decoded); err != nil {
		t.Fatalf("invalid JSON output: %v\n%s", err, stdout.String())
	}
	if decoded.Status != model.StatusFail || decoded.Summary.ChecksExecuted != 6 || decoded.Summary.High < 1 {
		t.Errorf("unexpected JSON report summary: %+v", decoded.Summary)
	}

	// 3. Exit 2 on invalid arguments or nonexistent path.
	stdout.Reset()
	stderr.Reset()
	if code := RunWithIO([]string{"scan", "--format", "invalid"}, &stdout, &stderr); code != ExitError {
		t.Errorf("invalid flag exit code = %d, want 2", code)
	}

	stdout.Reset()
	stderr.Reset()
	if code := RunWithIO([]string{"scan", filepath.Join(t.TempDir(), "missing-dir")}, &stdout, &stderr); code != ExitError {
		t.Errorf("missing directory exit code = %d, want 2", code)
	}

	// 4. Help and version return Exit 0.
	stdout.Reset()
	stderr.Reset()
	if code := RunWithIO([]string{"version"}, &stdout, &stderr); code != ExitOK || !strings.Contains(stdout.String(), "alafgadget v") {
		t.Errorf("version command failed: code=%d stdout=%q", code, stdout.String())
	}
}

func TestAppDualModeRouting(t *testing.T) {
	// 1. No args + TTY -> launches standalone TUI app.
	var stdout, stderr bytes.Buffer
	tuiLaunched := false
	code := runWithConfig(nil, ioConfig{
		stdout: &stdout,
		stderr: &stderr,
		isTTY:  func(_ io.Reader, _ io.Writer) bool { return true },
		runTUIApp: func(cfg terminal.AppConfig) error {
			tuiLaunched = true
			return nil
		},
	})
	if code != ExitOK || !tuiLaunched {
		t.Fatalf("expected TUI launch with ExitOK, got code=%d launched=%v", code, tuiLaunched)
	}

	// 2. No args + non-TTY -> prints usage cleanly without launching TUI.
	stdout.Reset()
	stderr.Reset()
	tuiLaunched = false
	code = runWithConfig(nil, ioConfig{
		stdout: &stdout,
		stderr: &stderr,
		isTTY:  func(_ io.Reader, _ io.Writer) bool { return false },
		runTUIApp: func(cfg terminal.AppConfig) error {
			tuiLaunched = true
			return nil
		},
	})
	if code != ExitOK || tuiLaunched {
		t.Fatalf("non-TTY no-args should not launch TUI: code=%d launched=%v", code, tuiLaunched)
	}
	if !strings.Contains(stdout.String(), "alafgadget scan") {
		t.Errorf("expected usage output on non-TTY no-args, got %q", stdout.String())
	}

	// 3. Unknown command -> prints usage to stderr and returns Exit 2.
	stdout.Reset()
	stderr.Reset()
	code = RunWithIO([]string{"unknown"}, &stdout, &stderr)
	if code != ExitError {
		t.Errorf("unknown command exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "alafgadget scan") {
		t.Errorf("expected usage text in stderr for unknown command, got %q", stderr.String())
	}
}

func TestAppScanExportsJSONFile(t *testing.T) {
	vulnDir := t.TempDir()
	writeFile(t, vulnDir, "db.go",
		"package vuln\n"+
			"import \"database/sql\"\n"+
			"func q(db *sql.DB, id string) { _, _ = db.Query(\"SELECT * FROM users WHERE id = \" + id) }\n",
	)
	outFile := filepath.Join(t.TempDir(), "reports", "scan.json")

	var stdout, stderr bytes.Buffer
	code := RunWithIO([]string{"scan", vulnDir, "--no-color", "-o", outFile}, &stdout, &stderr)
	if code != ExitBlocked {
		t.Fatalf("expected ExitBlocked (1), got %d (stderr=%s)", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "JSON report exported to:") {
		t.Errorf("expected export confirmation in text output, got:\n%s", stdout.String())
	}

	raw, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("read exported JSON file: %v", err)
	}
	var decoded report.Report
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("exported JSON invalid: %v", err)
	}
	if decoded.Summary.High < 1 || decoded.Status != model.StatusFail {
		t.Errorf("unexpected exported JSON report: %+v", decoded.Summary)
	}
}

func TestAppSelfScanExcludesTestdataAndPasses(t *testing.T) {
	repoRoot := filepath.Join("..", "..")
	var stdout, stderr bytes.Buffer
	code := RunWithIO([]string{"scan", repoRoot, "--exclude", "testdata", "--exclude", "Docs", "--format", "json"}, &stdout, &stderr)
	if code != ExitOK {
		t.Fatalf("self-scan failed with exit code %d:\nstdout=%s\nstderr=%s", code, stdout.String(), stderr.String())
	}
}

func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", rel, err)
	}
	if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}
