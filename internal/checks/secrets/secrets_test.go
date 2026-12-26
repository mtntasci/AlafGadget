package secrets

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mtntasci/AlafGadget/internal/model"
	"github.com/mtntasci/AlafGadget/internal/scanner"
)

func TestSecretsCheckRulesAndRedaction(t *testing.T) {
	root := t.TempDir()

	// Construct synthetic tokens via concatenation so repository secret scanners do not false-positive.
	stripeToken := "sk_" + "live_" + "1234567890abcdefghijklmnop"
	githubToken := "ghp" + "_" + "1234567890abcdefghijklmnopqrstuvwxyz"
	awsKey := "AKIA" + "IOSFODNN7EXAMPLZ"
	dbPass := "Pr0dDbP@ss9876"
	hardcodedSecret := "MyHardcodedSecret99"
	pkHeader := "-----BEGIN RSA " + "PRIVATE KEY-----"

	writeFile(t, root, "keys/server.pem", pkHeader+"\nMIIEowIBAAKCAQEAfakekeybody\n")
	writeFile(t, root, "config/tokens.go",
		"package config\n"+
			"const stripe = \""+stripeToken+"\"\n"+
			"const gh = \""+githubToken+"\"\n"+
			"const aws = \""+awsKey+"\"\n",
	)
	writeFile(t, root, "config/db.go",
		"package config\n"+
			"const dsn = \"postgres://admin:"+dbPass+"@db.internal:5432/prod\"\n",
	)
	writeFile(t, root, "config/auth.go",
		"package config\n"+
			"const jwt_secret = \""+hardcodedSecret+"\"\n",
	)
	writeFile(t, root, ".env", "APP_ENV=production\nSERVICE_KEY=real_live_value_12345\n")
	writeFile(t, root, "bin/data.bin", "sk_live_should_be_skipped\x00binary")

	scanRes, err := scanner.Scan(root, scanner.Options{})
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}

	res := New().Run(context.Background(), scanRes.Project)
	if res.Status != model.StatusFail {
		t.Fatalf("expected FAIL status, got %s (errors: %+v)", res.Status, res.Errors)
	}

	ruleCounts := make(map[string]int)
	rawSecrets := []string{stripeToken, githubToken, awsKey, dbPass, hardcodedSecret, "MIIEowIBAAKCAQEA"}

	for _, f := range res.Findings {
		ruleCounts[f.RuleID]++
		if f.File == "bin/data.bin" {
			t.Errorf("binary file bin/data.bin should have been skipped")
		}
		for _, raw := range rawSecrets {
			if strings.Contains(f.Evidence, raw) {
				t.Errorf("finding %s leaked raw secret %q in evidence %q", f.RuleID, raw, f.Evidence)
			}
		}
	}

	expectedRules := map[string]int{
		"AG-SEC-001": 1,
		"AG-SEC-002": 3,
		"AG-SEC-003": 1,
		"AG-SEC-004": 1,
		"AG-SEC-005": 1,
	}
	for rule, want := range expectedRules {
		if ruleCounts[rule] != want {
			t.Errorf("rule %s count = %d, want %d (all findings: %+v)", rule, ruleCounts[rule], want, res.Findings)
		}
	}
}

func TestSecretsCheckNegativePlaceholdersAndGitignoredEnv(t *testing.T) {
	root := t.TempDir()

	writeFile(t, root, ".gitignore", ".env\n.env.*\n")
	writeFile(t, root, ".env", "APP_URL=https://example.local\n")
	writeFile(t, root, ".env.example", "DB_PASSWORD=changeme_example\n")
	writeFile(t, root, "config/safe.go",
		"package config\n"+
			"import \"os\"\n"+
			"var apiKey = os.Getenv(\"API_KEY\")\n"+
			"var password = \"changeme_in_prod\"\n"+
			"var dbURL = \"postgres://user:${DB_PASS}@localhost:5432/app\"\n"+
			"// secret = \"commented_out_value_12345\"\n",
	)

	scanRes, err := scanner.Scan(root, scanner.Options{})
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}

	res := New().Run(context.Background(), scanRes.Project)
	if res.Status != model.StatusPass {
		t.Fatalf("expected PASS status, got %s with findings: %+v", res.Status, res.Findings)
	}
	if len(res.Findings) != 0 {
		t.Fatalf("expected 0 findings, got %+v", res.Findings)
	}
}

func TestSecretsCheckTestdataFixtures(t *testing.T) {
	fixtureDir := filepath.Join("..", "..", "..", "testdata", "secrets")
	scanRes, err := scanner.Scan(fixtureDir, scanner.Options{})
	if err != nil {
		t.Fatalf("Scan testdata/secrets failed: %v", err)
	}

	res := New().Run(context.Background(), scanRes.Project)
	if res.Status != model.StatusFail {
		t.Fatalf("expected FAIL on testdata/secrets, got %s", res.Status)
	}

	foundRules := make(map[string]bool)
	for _, f := range res.Findings {
		foundRules[f.RuleID] = true
		if f.File == "negative_safe.go" {
			t.Errorf("unexpected finding in negative_safe.go: %+v", f)
		}
	}

	for _, wantRule := range []string{"AG-SEC-003", "AG-SEC-004"} {
		if !foundRules[wantRule] {
			t.Errorf("expected rule %s in testdata/secrets findings", wantRule)
		}
	}
}

func TestSecretsCheckUnreadableFileReturnsUnknown(t *testing.T) {
	proj := model.Project{
		RootPath: t.TempDir(),
		Files: []model.FileEntry{
			{
				RelPath: "missing.go",
				AbsPath: filepath.Join(t.TempDir(), "does_not_exist.go"),
			},
		},
	}

	res := New().Run(context.Background(), proj)
	if res.Status != model.StatusUnknown {
		t.Fatalf("expected UNKNOWN status on unreadable file, got %s", res.Status)
	}
	if len(res.Errors) != 1 || res.Errors[0].File != "missing.go" {
		t.Fatalf("expected 1 ScanError for missing.go, got %+v", res.Errors)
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
