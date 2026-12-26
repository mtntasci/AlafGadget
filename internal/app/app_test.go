package app

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mtntasci/AlafGadget/internal/model"
	"github.com/mtntasci/AlafGadget/internal/report"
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
