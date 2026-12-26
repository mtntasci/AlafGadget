package scanner

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestScanBasicDeterministicOrderAndExcludes(t *testing.T) {
	root := t.TempDir()

	mustWrite := func(rel string, data []byte) {
		t.Helper()
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", rel, err)
		}
		if err := os.WriteFile(full, data, 0o600); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}

	mustWrite("z.go", []byte("package z\n"))
	mustWrite("a/b.txt", []byte("hello"))
	mustWrite("bin/app.bin", []byte{0x7f, 'E', 'L', 'F', 0x00})
	mustWrite("node_modules/pkg/index.js", []byte("console.log(1)"))
	mustWrite(".git/HEAD", []byte("ref: refs/heads/main\n"))
	mustWrite("testdata/ignore.go", []byte("package ignore\n"))

	res, err := Scan(root, Options{Excludes: []string{"testdata"}})
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}
	if len(res.Errors) != 0 {
		t.Fatalf("expected 0 scan errors, got %+v", res.Errors)
	}

	wantPaths := []string{"a/b.txt", "bin/app.bin", "z.go"}
	if len(res.Project.Files) != len(wantPaths) {
		t.Fatalf("got %d files (%+v), want %d (%v)", len(res.Project.Files), res.Project.Files, len(wantPaths), wantPaths)
	}

	for i, want := range wantPaths {
		got := res.Project.Files[i]
		if got.RelPath != want {
			t.Errorf("Files[%d].RelPath = %q, want %q", i, got.RelPath, want)
		}
		if _, ok := res.Project.FileIndex[want]; !ok {
			t.Errorf("FileIndex missing key %q", want)
		}
	}

	if !res.Project.FileIndex["bin/app.bin"].IsBinary {
		t.Errorf("expected bin/app.bin to be marked IsBinary=true")
	}
	if res.Project.FileIndex["z.go"].IsBinary {
		t.Errorf("expected z.go to be marked IsBinary=false")
	}
}

func TestIsWithinRoot(t *testing.T) {
	root := filepath.Join(t.TempDir(), "project")
	outside := filepath.Join(t.TempDir(), "outside")

	tests := []struct {
		name   string
		target string
		want   bool
	}{
		{"same dir", root, true},
		{"child file", filepath.Join(root, "src", "main.go"), true},
		{"outside sibling", outside, false},
		{"parent dir", filepath.Dir(root), false},
		{"prefix collision", root + "-other", false},
	}

	for _, tc := range tests {
		if got := isWithinRoot(root, tc.target); got != tc.want {
			t.Errorf("%s: isWithinRoot(%q, %q) = %v, want %v", tc.name, root, tc.target, got, tc.want)
		}
	}
}

func TestScanSkipsExternalSymlink(t *testing.T) {
	outsideDir := t.TempDir()
	outsideFile := filepath.Join(outsideDir, "secret.txt")
	if err := os.WriteFile(outsideFile, []byte("outside secret"), 0o600); err != nil {
		t.Fatalf("write outside file: %v", err)
	}

	root := t.TempDir()
	insideFile := filepath.Join(root, "inside.txt")
	if err := os.WriteFile(insideFile, []byte("inside"), 0o600); err != nil {
		t.Fatalf("write inside file: %v", err)
	}

	escapeLink := filepath.Join(root, "escape.txt")
	if err := os.Symlink(outsideFile, escapeLink); err != nil {
		if runtime.GOOS == "windows" {
			t.Skipf("skipping OS symlink test on Windows without symlink privilege: %v", err)
		}
		t.Fatalf("create symlink: %v", err)
	}

	res, err := Scan(root, Options{})
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}

	if _, found := res.Project.FileIndex["escape.txt"]; found {
		t.Errorf("external symlink escape.txt should have been skipped")
	}
	if _, found := res.Project.FileIndex["inside.txt"]; !found {
		t.Errorf("inside.txt should have been scanned")
	}
}

func TestScanRecordsNonFatalReadError(t *testing.T) {
	root := t.TempDir()
	goodFile := filepath.Join(root, "good.txt")
	badFile := filepath.Join(root, "unreadable.txt")
	if err := os.WriteFile(goodFile, []byte("ok"), 0o600); err != nil {
		t.Fatalf("write good file: %v", err)
	}
	if err := os.WriteFile(badFile, []byte("secret"), 0o600); err != nil {
		t.Fatalf("write bad file: %v", err)
	}

	s := New(Options{})
	s.detectBinary = func(path string) (bool, error) {
		if filepath.Base(path) == "unreadable.txt" {
			return false, errors.New("permission denied")
		}
		return DetectBinary(path)
	}

	res, err := s.Scan(root)
	if err != nil {
		t.Fatalf("Scan should not fail fatally on single-file read error: %v", err)
	}
	if len(res.Errors) != 1 {
		t.Fatalf("expected 1 ScanError, got %d (%+v)", len(res.Errors), res.Errors)
	}
	if res.Errors[0].File != "unreadable.txt" || res.Errors[0].Phase != "scan" {
		t.Errorf("unexpected ScanError: %+v", res.Errors[0])
	}
	if _, ok := res.Project.FileIndex["good.txt"]; !ok {
		t.Errorf("expected good.txt to still be scanned")
	}
}

func TestScanInvalidRootReturnsFatalError(t *testing.T) {
	nonexistent := filepath.Join(t.TempDir(), "does-not-exist")
	if _, err := Scan(nonexistent, Options{}); err == nil {
		t.Fatalf("expected fatal error for nonexistent root path")
	}

	fileRoot := filepath.Join(t.TempDir(), "file.txt")
	if err := os.WriteFile(fileRoot, []byte("x"), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if _, err := Scan(fileRoot, Options{}); err == nil {
		t.Fatalf("expected fatal error when root path is a file, not a directory")
	}
}
