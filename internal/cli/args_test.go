package cli

import (
	"slices"
	"strings"
	"testing"

	"github.com/mtntasci/AlafGadget/internal/model"
)

func TestParseFlagOrderingAndDefaults(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		wantPath    string
		wantFormat  Format
		wantSev     model.Severity
		wantNoColor bool
		wantExclude []string
	}{
		{
			name:       "defaults",
			args:       []string{"scan"},
			wantPath:   ".",
			wantFormat: FormatText,
			wantSev:    model.SeverityInfo,
		},
		{
			name:        "path before flags",
			args:        []string{"scan", "./my-app", "--format", "json", "--severity", "high", "--no-color"},
			wantPath:    "./my-app",
			wantFormat:  FormatJSON,
			wantSev:     model.SeverityHigh,
			wantNoColor: true,
		},
		{
			name:        "flags before path",
			args:        []string{"scan", "--format=json", "--severity=critical", "./my-app"},
			wantPath:    "./my-app",
			wantFormat:  FormatJSON,
			wantSev:     model.SeverityCritical,
			wantNoColor: false,
		},
		{
			name:        "repeatable and comma-separated excludes around path",
			args:        []string{"scan", "--exclude", "testdata", "./repo", "--exclude", "*.gen.go,docs"},
			wantPath:    "./repo",
			wantFormat:  FormatText,
			wantSev:     model.SeverityInfo,
			wantExclude: []string{"testdata", "*.gen.go", "docs"},
		},
	}

	for _, tc := range tests {
		cfg, err := Parse(tc.args)
		if err != nil {
			t.Fatalf("%s: Parse(%v) unexpected error: %v", tc.name, tc.args, err)
		}
		if cfg.Command != CmdScan {
			t.Errorf("%s: Command = %s, want scan", tc.name, cfg.Command)
		}
		if cfg.TargetPath != tc.wantPath {
			t.Errorf("%s: TargetPath = %q, want %q", tc.name, cfg.TargetPath, tc.wantPath)
		}
		if cfg.Format != tc.wantFormat {
			t.Errorf("%s: Format = %q, want %q", tc.name, cfg.Format, tc.wantFormat)
		}
		if cfg.MinSeverity != tc.wantSev {
			t.Errorf("%s: MinSeverity = %q, want %q", tc.name, cfg.MinSeverity, tc.wantSev)
		}
		if cfg.NoColor != tc.wantNoColor {
			t.Errorf("%s: NoColor = %v, want %v", tc.name, cfg.NoColor, tc.wantNoColor)
		}
		if !slices.Equal(cfg.Excludes, tc.wantExclude) {
			t.Errorf("%s: Excludes = %v, want %v", tc.name, cfg.Excludes, tc.wantExclude)
		}
	}
}

func TestParseHelpAndVersion(t *testing.T) {
	for _, args := range [][]string{{}, {"help"}, {"--help"}, {"-h"}, {"scan", "--help"}} {
		cfg, err := Parse(args)
		if err != nil || cfg.Command != CmdHelp {
			t.Errorf("Parse(%v) = (%+v, %v), want CmdHelp", args, cfg, err)
		}
	}

	for _, args := range [][]string{{"version"}, {"--version"}, {"-v"}} {
		cfg, err := Parse(args)
		if err != nil || cfg.Command != CmdVersion {
			t.Errorf("Parse(%v) = (%+v, %v), want CmdVersion", args, cfg, err)
		}
	}

	if !strings.Contains(VersionText(), Version) {
		t.Errorf("VersionText() missing version %s", Version)
	}
	if !strings.Contains(UsageText(), "alafgadget scan") {
		t.Errorf("UsageText() missing scan usage")
	}
}

func TestParseInvalidArgsReturnError(t *testing.T) {
	cases := [][]string{
		{"unknown"},
		{"scan", "--format", "xml"},
		{"scan", "--severity", "blocker"},
		{"scan", "--nonexistent"},
		{"scan", "dir1", "dir2"},
	}

	for _, args := range cases {
		if _, err := Parse(args); err == nil {
			t.Errorf("Parse(%v) expected error, got nil", args)
		}
	}
}

func TestParseOutputFlagLongAndShort(t *testing.T) {
	cfg, err := Parse([]string{"scan", ".", "--output", "reports/out.json"})
	if err != nil {
		t.Fatalf("Parse --output failed: %v", err)
	}
	if cfg.OutputPath != "reports/out.json" {
		t.Errorf("OutputPath = %q, want reports/out.json", cfg.OutputPath)
	}

	cfg, err = Parse([]string{"scan", "-o", "result.json", "./repo"})
	if err != nil {
		t.Fatalf("Parse -o failed: %v", err)
	}
	if cfg.OutputPath != "result.json" || cfg.TargetPath != "./repo" {
		t.Errorf("got OutputPath=%q TargetPath=%q, want result.json / ./repo", cfg.OutputPath, cfg.TargetPath)
	}
}
