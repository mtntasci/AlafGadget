package permissions

import (
	"context"
	"io/fs"
	"testing"

	"github.com/mtntasci/AlafGadget/internal/model"
)

func TestPermissionsCheckUnixRules(t *testing.T) {
	proj := model.Project{
		Name: "perm-demo",
		Files: []model.FileEntry{
			// AG-PRM-001: private key readable by group/others
			{RelPath: "keys/id_rsa", Mode: fs.FileMode(0o644)},
			// Safe private key (0600)
			{RelPath: "keys/safe.pem", Mode: fs.FileMode(0o600)},
			// AG-PRM-002: world-readable .env
			{RelPath: ".env", Mode: fs.FileMode(0o644)},
			// Safe .env (0600)
			{RelPath: "sub/.env", Mode: fs.FileMode(0o600)},
			// AG-PRM-003: world-writable regular file
			{RelPath: "scripts/deploy.sh", Mode: fs.FileMode(0o777)},
			// Safe executable script (0755)
			{RelPath: "scripts/build.sh", Mode: fs.FileMode(0o755)},
			// AG-PRM-004: executable source/config file
			{RelPath: "config/app.json", Mode: fs.FileMode(0o755)},
			// Safe source file (0644)
			{RelPath: "main.go", Mode: fs.FileMode(0o644)},
		},
	}

	chk := &Check{goos: "linux"}
	res := chk.Run(context.Background(), proj)
	if res.Status != model.StatusFail {
		t.Fatalf("expected FAIL status on unix, got %s", res.Status)
	}

	counts := make(map[string]int)
	for _, f := range res.Findings {
		counts[f.RuleID]++
		if f.File == "keys/safe.pem" || f.File == "sub/.env" || f.File == "scripts/build.sh" || f.File == "main.go" {
			t.Errorf("unexpected finding for safe file %s: %+v", f.File, f)
		}
	}

	want := map[string]int{
		"AG-PRM-001": 1,
		"AG-PRM-002": 1,
		"AG-PRM-003": 1,
		"AG-PRM-004": 1,
	}
	for rule, wantCount := range want {
		if counts[rule] != wantCount {
			t.Errorf("rule %s count = %d, want %d (findings: %+v)", rule, counts[rule], wantCount, res.Findings)
		}
	}
}

func TestPermissionsCheckSkipsOnWindows(t *testing.T) {
	proj := model.Project{
		Name: "win-demo",
		Files: []model.FileEntry{
			{RelPath: "keys/id_rsa", Mode: fs.FileMode(0o666)},
			{RelPath: ".env", Mode: fs.FileMode(0o666)},
		},
	}

	chk := &Check{goos: "windows"}
	res := chk.Run(context.Background(), proj)
	if res.Status != model.StatusPass {
		t.Fatalf("expected PASS status on windows, got %s (findings: %+v)", res.Status, res.Findings)
	}
	if len(res.Findings) != 0 {
		t.Fatalf("expected 0 findings on windows, got %+v", res.Findings)
	}
}
