package docker

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mtntasci/AlafGadget/internal/model"
	"github.com/mtntasci/AlafGadget/internal/scanner"
)

func TestDockerCheckPositiveAndNegativeFixtures(t *testing.T) {
	fixtureDir := filepath.Join("..", "..", "..", "testdata", "docker")
	scanRes, err := scanner.Scan(fixtureDir, scanner.Options{})
	if err != nil {
		t.Fatalf("Scan testdata/docker failed: %v", err)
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
		if f.File == "Dockerfile.safe" || f.File == "docker-compose.safe.yml" {
			t.Errorf("unexpected finding in safe fixture %s: %+v", f.File, f)
		}
		if strings.Contains(f.Evidence, "SuperDockerSecret99") {
			t.Errorf("AG-DOC-003 leaked raw secret in evidence: %q", f.Evidence)
		}
	}

	want := map[string]int{
		"AG-DOC-001": 2,
		"AG-DOC-002": 1,
		"AG-DOC-003": 1,
		"AG-DOC-004": 1,
		"AG-DOC-005": 1,
		"AG-DOC-006": 3,
	}
	for rule, wantCount := range want {
		if ruleCounts[rule] != wantCount {
			t.Errorf("rule %s count = %d, want %d (findings: %+v)", rule, ruleCounts[rule], wantCount, res.Findings)
		}
	}
}

func TestDockerCheckInvalidComposeReturnsUnknown(t *testing.T) {
	dir := t.TempDir()
	badCompose := filepath.Join(dir, "docker-compose.yml")
	if err := os.WriteFile(badCompose, []byte("services:\n  api: [broken\n"), 0o600); err != nil {
		t.Fatalf("write invalid compose: %v", err)
	}

	scanRes, err := scanner.Scan(dir, scanner.Options{})
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}

	res := New().Run(context.Background(), scanRes.Project)
	if res.Status != model.StatusUnknown {
		t.Fatalf("expected UNKNOWN status on invalid YAML, got %s", res.Status)
	}
	if len(res.Errors) != 1 || res.Errors[0].File != "docker-compose.yml" {
		t.Fatalf("expected 1 ScanError for docker-compose.yml, got %+v", res.Errors)
	}
}
