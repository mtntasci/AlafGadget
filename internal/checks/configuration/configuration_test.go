package configuration

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mtntasci/AlafGadget/internal/model"
	"github.com/mtntasci/AlafGadget/internal/scanner"
)

func TestConfigurationCheckFixtures(t *testing.T) {
	fixtureDir := filepath.Join("..", "..", "..", "testdata", "configuration")
	scanRes, err := scanner.Scan(fixtureDir, scanner.Options{})
	if err != nil {
		t.Fatalf("Scan testdata/configuration failed: %v", err)
	}

	res := New().Run(context.Background(), scanRes.Project)
	if res.Status != model.StatusFail {
		t.Fatalf("expected FAIL status, got %s (errors: %+v)", res.Status, res.Errors)
	}
	if len(res.Errors) != 0 {
		t.Fatalf("expected 0 errors, got %+v", res.Errors)
	}

	ruleCounts := make(map[string]int)
	for _, f := range res.Findings {
		ruleCounts[f.RuleID]++
		if strings.HasPrefix(f.File, "safe") {
			t.Errorf("unexpected finding in safe fixture %s: %+v", f.File, f)
		}
		if f.RuleID == "AG-CFG-004" && strings.Contains(f.Evidence, "admin"+":"+"admin") {
			t.Errorf("AG-CFG-004 leaked raw default credentials in evidence: %q", f.Evidence)
		}
	}

	want := map[string]int{
		"AG-CFG-001": 3,
		"AG-CFG-002": 2,
		"AG-CFG-003": 2,
		"AG-CFG-004": 2,
	}
	for rule, wantCount := range want {
		if ruleCounts[rule] != wantCount {
			t.Errorf("rule %s count = %d, want %d (findings: %+v)", rule, ruleCounts[rule], wantCount, res.Findings)
		}
	}
}
