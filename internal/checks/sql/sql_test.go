package sql

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/mtntasci/AlafGadget/internal/model"
	"github.com/mtntasci/AlafGadget/internal/scanner"
)

func TestSQLCheckPolyglotFixtures(t *testing.T) {
	fixtureDir := filepath.Join("..", "..", "..", "testdata", "sql", "polyglot")
	scanRes, err := scanner.Scan(fixtureDir, scanner.Options{})
	if err != nil {
		t.Fatalf("Scan testdata/sql/polyglot failed: %v", err)
	}

	res := New().Run(context.Background(), scanRes.Project)
	if res.Status != model.StatusFail {
		t.Fatalf("expected FAIL status, got %s (errors: %+v)", res.Status, res.Errors)
	}
	if len(res.Errors) != 0 {
		t.Fatalf("expected 0 errors, got %+v", res.Errors)
	}

	byFile := make(map[string]int)
	for _, f := range res.Findings {
		if f.RuleID != "AG-SQL-003" {
			t.Errorf("expected rule AG-SQL-003, got %s", f.RuleID)
		}
		byFile[f.File]++
	}

	wantCounts := map[string]int{
		"vulnerable.js":  2,
		"vulnerable.py":  3,
		"vulnerable.php": 2,
		"vulnerable.rb":  1,
		"safe.js":        0,
		"safe.py":        0,
		"safe.php":       0,
	}

	for file, want := range wantCounts {
		if byFile[file] != want {
			t.Errorf("file %s finding count = %d, want %d (all findings: %+v)", file, byFile[file], want, res.Findings)
		}
	}
}

func TestSQLCheckEndToEndGoAndPolyglot(t *testing.T) {
	fixtureDir := filepath.Join("..", "..", "..", "testdata", "sql")
	scanRes, err := scanner.Scan(fixtureDir, scanner.Options{})
	if err != nil {
		t.Fatalf("Scan testdata/sql failed: %v", err)
	}

	res := New().Run(context.Background(), scanRes.Project)
	if res.Status != model.StatusFail {
		t.Fatalf("expected FAIL status, got %s", res.Status)
	}

	seenRules := make(map[string]bool)
	for _, f := range res.Findings {
		seenRules[f.RuleID] = true
	}

	for _, rule := range []string{"AG-SQL-001", "AG-SQL-002", "AG-SQL-003"} {
		if !seenRules[rule] {
			t.Errorf("expected rule %s in combined SQL check findings", rule)
		}
	}
}
