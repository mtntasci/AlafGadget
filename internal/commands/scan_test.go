package commands

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mtntasci/AlafGadget/internal/advisories"
	"github.com/mtntasci/AlafGadget/internal/system"
)

func TestScanCommandOfflineIncludesFindingsSystemAndPerformance(t *testing.T) {
	dir := t.TempDir()
	vulnGo := filepath.Join(dir, "repo.go")
	src := "package demo\nimport \"database/sql\"\nfunc f(db *sql.DB, id string) { _, _ = db.Query(\"SELECT * FROM users WHERE id = \" + id) }\n"
	if err := os.WriteFile(vulnGo, []byte(src), 0o600); err != nil {
		t.Fatalf("write repo.go: %v", err)
	}

	reg := DefaultRegistry()
	env := Env{
		WorkDir:      dir,
		Version:      "0.1.0",
		Width:        80,
		ColorEnabled: false,
		Registry:     reg,
		AdvisoriesClient: &advisories.Client{
			Endpoint: "http://127.0.0.1:1", // Offline simulation.
		},
		CollectSystem: func(_ context.Context, _ string) system.Snapshot {
			return system.Snapshot{
				OSDisplay:    "Linux",
				Arch:         "amd64",
				CPUPercent:   12.0,
				CPUAvailable: true,
				MemUsedGB:    4.0,
				MemTotalGB:   16.0,
				MemAvailable: true,
			}
		},
	}

	out, err := reg.Dispatch(context.Background(), "scan", env)
	if err != nil {
		t.Fatalf("scan command failed offline: %v", err)
	}

	for _, want := range []string{"AG-SQL-001", "BLOCKED (Exit 1)", "Scan Performance"} {
		if !strings.Contains(out.Body, want) {
			t.Errorf("scan output missing %q:\n%s", want, out.Body)
		}
	}
	if strings.Contains(out.Body, "System Snapshot") {
		t.Errorf("scan output should not include System Snapshot panel")
	}
	if strings.Contains(out.Body, "Recent Critical Advisories") {
		t.Errorf("offline scan should silently skip advisories panel")
	}
	if out.Report == nil {
		t.Fatalf("expected out.Report to be populated for subsequent export")
	}

	// Test interactive `export` command after `scan`.
	env.LastReport = out.Report
	exportOut, err := reg.Dispatch(context.Background(), "export out/report.json", env)
	if err != nil {
		t.Fatalf("export command failed: %v", err)
	}
	if !strings.Contains(exportOut.Body, "JSON Report Exported") {
		t.Errorf("unexpected export output:\n%s", exportOut.Body)
	}
	exportedPath := filepath.Join(dir, "out", "report.json")
	if _, err := os.Stat(exportedPath); err != nil {
		t.Fatalf("expected exported JSON file at %s: %v", exportedPath, err)
	}
}
