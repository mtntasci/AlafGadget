package dependencies

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/mtntasci/AlafGadget/internal/model"
	"github.com/mtntasci/AlafGadget/internal/scanner"
)

func TestDependenciesCheckFixtures(t *testing.T) {
	fixtureDir := filepath.Join("..", "..", "..", "testdata", "dependencies")
	scanRes, err := scanner.Scan(fixtureDir, scanner.Options{})
	if err != nil {
		t.Fatalf("Scan testdata/dependencies failed: %v", err)
	}

	res := New().Run(context.Background(), scanRes.Project)
	if res.Status != model.StatusFail {
		t.Fatalf("expected FAIL status, got %s (errors: %+v)", res.Status, res.Errors)
	}
	if len(res.Errors) != 0 {
		t.Fatalf("expected 0 errors, got %+v", res.Errors)
	}

	counts := make(map[string]int)
	for _, f := range res.Findings {
		counts[f.RuleID]++
		if filepath.Dir(f.File) == "safe" {
			t.Errorf("unexpected finding in safe fixture %s: %+v", f.File, f)
		}
	}

	want := map[string]int{
		"AG-DEP-001": 1,
		"AG-DEP-002": 3,
		"AG-DEP-003": 3,
		"AG-DEP-004": 2,
	}
	for rule, wantCount := range want {
		if counts[rule] != wantCount {
			t.Errorf("rule %s count = %d, want %d (findings: %+v)", rule, counts[rule], wantCount, res.Findings)
		}
	}
}

func TestDependenciesCheckInvalidManifestReturnsUnknown(t *testing.T) {
	dir := t.TempDir()
	badPkg := filepath.Join(dir, "package.json")
	if err := os.WriteFile(badPkg, []byte(`{"dependencies": {`), 0o600); err != nil {
		t.Fatalf("write invalid package.json: %v", err)
	}

	scanRes, err := scanner.Scan(dir, scanner.Options{})
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}

	res := New().Run(context.Background(), scanRes.Project)
	if res.Status != model.StatusUnknown {
		t.Fatalf("expected UNKNOWN on invalid package.json, got %s", res.Status)
	}
	if len(res.Errors) != 1 || res.Errors[0].File != "package.json" {
		t.Fatalf("expected 1 ScanError for package.json, got %+v", res.Errors)
	}
}
