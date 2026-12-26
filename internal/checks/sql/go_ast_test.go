package sql

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mtntasci/AlafGadget/internal/model"
)

func TestAnalyzeGoFilePositiveAndNegativeFixtures(t *testing.T) {
	posPath := filepath.Join("..", "..", "..", "testdata", "sql", "go", "vulnerable.go")
	posEntry := model.FileEntry{RelPath: "vulnerable.go", AbsPath: posPath}

	findings, scanErr := analyzeGoFile(posEntry)
	if scanErr != nil {
		t.Fatalf("unexpected scanErr on vulnerable.go: %+v", scanErr)
	}

	counts := make(map[string]int)
	for _, f := range findings {
		counts[f.RuleID]++
		if f.Line <= 0 || f.Column <= 0 {
			t.Errorf("expected positive line/column, got %+v", f)
		}
	}

	if counts["AG-SQL-001"] != 3 {
		t.Errorf("AG-SQL-001 count = %d, want 3 (findings: %+v)", counts["AG-SQL-001"], findings)
	}
	if counts["AG-SQL-002"] != 2 {
		t.Errorf("AG-SQL-002 count = %d, want 2 (findings: %+v)", counts["AG-SQL-002"], findings)
	}

	negPath := filepath.Join("..", "..", "..", "testdata", "sql", "go", "safe.go")
	negEntry := model.FileEntry{RelPath: "safe.go", AbsPath: negPath}

	negFindings, negErr := analyzeGoFile(negEntry)
	if negErr != nil {
		t.Fatalf("unexpected scanErr on safe.go: %+v", negErr)
	}
	if len(negFindings) != 0 {
		t.Errorf("expected 0 findings on safe.go, got %+v", negFindings)
	}
}

func TestAnalyzeGoFileBrokenSyntaxReturnsScanError(t *testing.T) {
	dir := t.TempDir()
	brokenPath := filepath.Join(dir, "broken.go")
	if err := os.WriteFile(brokenPath, []byte("package broken\nfunc bad( {\n"), 0o600); err != nil {
		t.Fatalf("write broken.go: %v", err)
	}

	findings, scanErr := analyzeGoFile(model.FileEntry{RelPath: "broken.go", AbsPath: brokenPath})
	if len(findings) != 0 {
		t.Errorf("expected 0 findings on broken syntax, got %+v", findings)
	}
	if scanErr == nil {
		t.Fatalf("expected ScanError on broken Go syntax, got nil")
	}
	if scanErr.File != "broken.go" || scanErr.Phase != "check" {
		t.Errorf("unexpected ScanError: %+v", scanErr)
	}
}
