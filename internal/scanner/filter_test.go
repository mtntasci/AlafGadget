package scanner

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFilterDefaultExcludes(t *testing.T) {
	f := NewFilter(nil)

	tests := []struct {
		relPath string
		isDir   bool
		want    bool
	}{
		{".git", true, true},
		{".git/config", false, true},
		{"node_modules", true, true},
		{"web/node_modules/pkg/index.js", false, true},
		{"vendor/module/a.go", false, true},
		{"dist/bundle.js", false, true},
		{"build/output.bin", false, true},
		{"coverage/lcov.info", false, true},
		{".next/static/chunk.js", false, true},
		{".cache/data", false, true},
		{"tmp/session.txt", false, true},
		{"src/main.go", false, false},
		{"internal/scanner/filter.go", false, false},
		{"docs/readme.md", false, false},
	}

	for _, tc := range tests {
		if got := f.ShouldExclude(tc.relPath, tc.isDir); got != tc.want {
			t.Errorf("ShouldExclude(%q, %v) = %v, want %v", tc.relPath, tc.isDir, got, tc.want)
		}
	}
}

func TestFilterUserExcludes(t *testing.T) {
	f := NewFilter([]string{"testdata", "*.gen.go", "scripts/legacy", " *.log "})

	tests := []struct {
		relPath string
		isDir   bool
		want    bool
	}{
		{"testdata", true, true},
		{"testdata/secrets/sample.env", false, true},
		{"internal/api/types.gen.go", false, true},
		{"types.gen.go", false, true},
		{"internal/api/types.go", false, false},
		{"scripts/legacy/old.sh", false, true},
		{"scripts/new.sh", false, false},
		{"logs/app.log", false, true},
		{"app.log", false, true},
		{"README.md", false, false},
	}

	for _, tc := range tests {
		if got := f.ShouldExclude(tc.relPath, tc.isDir); got != tc.want {
			t.Errorf("ShouldExclude(%q, %v) = %v, want %v", tc.relPath, tc.isDir, got, tc.want)
		}
	}
}

func TestDetectBinary(t *testing.T) {
	dir := t.TempDir()

	textFile := filepath.Join(dir, "plain.txt")
	if err := os.WriteFile(textFile, []byte("hello world\nsecond line\n"), 0o600); err != nil {
		t.Fatalf("write text file: %v", err)
	}

	emptyFile := filepath.Join(dir, "empty.txt")
	if err := os.WriteFile(emptyFile, nil, 0o600); err != nil {
		t.Fatalf("write empty file: %v", err)
	}

	binFile := filepath.Join(dir, "binary.bin")
	binData := append([]byte("ELF\x7f"), 0x00, 0x01, 0x02)
	if err := os.WriteFile(binFile, binData, 0o600); err != nil {
		t.Fatalf("write binary file: %v", err)
	}

	// NUL byte after 512 bytes should not be flagged as binary per specification.
	lateNulFile := filepath.Join(dir, "late_nul.txt")
	lateData := append([]byte(strings.Repeat("a", BinarySniffBytes+10)), 0x00)
	if err := os.WriteFile(lateNulFile, lateData, 0o600); err != nil {
		t.Fatalf("write late nul file: %v", err)
	}

	tests := []struct {
		name string
		path string
		want bool
	}{
		{"plain text", textFile, false},
		{"empty file", emptyFile, false},
		{"binary with nul", binFile, true},
		{"nul beyond 512 bytes", lateNulFile, false},
	}

	for _, tc := range tests {
		got, err := DetectBinary(tc.path)
		if err != nil {
			t.Fatalf("%s: DetectBinary error: %v", tc.name, err)
		}
		if got != tc.want {
			t.Errorf("%s: DetectBinary = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestStreamLinesLongSingleLine(t *testing.T) {
	dir := t.TempDir()
	minified := filepath.Join(dir, "bundle.min.js")

	// Create a 256 KiB single line (well beyond bufio.Scanner's default 64 KiB token limit).
	longLine := "var x = \"" + strings.Repeat("a", 256*1024) + "\";"
	content := "line1\n" + longLine + "\nline3\n"
	if err := os.WriteFile(minified, []byte(content), 0o600); err != nil {
		t.Fatalf("write minified file: %v", err)
	}

	var gotLines []string
	var gotNums []int
	err := StreamLines(minified, func(lineNum int, line string) error {
		gotNums = append(gotNums, lineNum)
		gotLines = append(gotLines, line)
		return nil
	})
	if err != nil {
		t.Fatalf("StreamLines failed on long line: %v", err)
	}

	if len(gotLines) != 3 {
		t.Fatalf("expected 3 lines, got %d", len(gotLines))
	}
	if gotNums[0] != 1 || gotNums[1] != 2 || gotNums[2] != 3 {
		t.Errorf("unexpected line numbers: %v", gotNums)
	}
	if len(gotLines[1]) != len(longLine) {
		t.Errorf("long line length = %d, want %d", len(gotLines[1]), len(longLine))
	}
}

func TestStreamLinesEarlyStopAndError(t *testing.T) {
	dir := t.TempDir()
	sample := filepath.Join(dir, "sample.txt")
	if err := os.WriteFile(sample, []byte("a\nb\nc\nd\n"), 0o600); err != nil {
		t.Fatalf("write sample file: %v", err)
	}

	count := 0
	err := StreamLines(sample, func(lineNum int, line string) error {
		count++
		if lineNum == 2 {
			return ErrStopStreaming
		}
		return nil
	})
	if err != nil {
		t.Fatalf("expected nil on ErrStopStreaming, got %v", err)
	}
	if count != 2 {
		t.Errorf("expected callback count 2, got %d", count)
	}

	sentinel := errors.New("boom")
	err = StreamLines(sample, func(lineNum int, line string) error {
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Errorf("expected sentinel error, got %v", err)
	}
}
