package model

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestSeverityRank(t *testing.T) {
	tests := []struct {
		severity Severity
		want     int
	}{
		{SeverityCritical, 5},
		{SeverityHigh, 4},
		{SeverityMedium, 3},
		{SeverityLow, 2},
		{SeverityInfo, 1},
		{Severity("unknown"), 0},
		{Severity(""), 0},
	}

	for _, tc := range tests {
		if got := SeverityRank(tc.severity); got != tc.want {
			t.Errorf("SeverityRank(%q) = %d, want %d", tc.severity, got, tc.want)
		}
		if got := tc.severity.Rank(); got != tc.want {
			t.Errorf("(%q).Rank() = %d, want %d", tc.severity, got, tc.want)
		}
	}
}

func TestParseSeverity(t *testing.T) {
	valid := []struct {
		input string
		want  Severity
	}{
		{"critical", SeverityCritical},
		{"CRITICAL", SeverityCritical},
		{" High ", SeverityHigh},
		{"medium", SeverityMedium},
		{"LOW", SeverityLow},
		{"info", SeverityInfo},
	}

	for _, tc := range valid {
		got, err := ParseSeverity(tc.input)
		if err != nil {
			t.Fatalf("ParseSeverity(%q) unexpected error: %v", tc.input, err)
		}
		if got != tc.want {
			t.Errorf("ParseSeverity(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}

	invalid := []string{"", "warn", "warning", "error", "severe", "123"}
	for _, input := range invalid {
		if _, err := ParseSeverity(input); err == nil {
			t.Errorf("ParseSeverity(%q) expected error, got nil", input)
		}
	}
}

func TestCompareAndSortFindingsConsistentOrder(t *testing.T) {
	expected := []Finding{
		{Severity: SeverityCritical, File: "a.go", Line: 1, Column: 1, RuleID: "AG-SEC-001"},
		{Severity: SeverityHigh, File: "a.go", Line: 10, Column: 2, RuleID: "AG-SEC-002"},
		{Severity: SeverityHigh, File: "a.go", Line: 10, Column: 5, RuleID: "AG-SEC-002"},
		{Severity: SeverityHigh, File: "a.go", Line: 10, Column: 5, RuleID: "AG-SQL-001"},
		{Severity: SeverityHigh, File: "b.go", Line: 3, Column: 1, RuleID: "AG-SEC-002"},
		{Severity: SeverityMedium, File: "a.go", Line: 1, Column: 1, RuleID: "AG-CFG-002"},
		{Severity: SeverityLow, File: "Dockerfile", Line: 8, Column: 1, RuleID: "AG-DOC-004"},
		{Severity: SeverityInfo, File: "README.md", Line: 1, Column: 1, RuleID: "AG-INF-001"},
	}

	rng := rand.New(rand.NewPCG(42, 99))
	for iter := 0; iter < 25; iter++ {
		shuffled := slices.Clone(expected)
		rng.Shuffle(len(shuffled), func(i, j int) {
			shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
		})

		SortFindings(shuffled)

		if !slices.Equal(shuffled, expected) {
			t.Fatalf("iteration %d: SortFindings produced unexpected order:\ngot:  %+v\nwant: %+v", iter, shuffled, expected)
		}
	}
}

func TestScanErrorJSONOmitEmpty(t *testing.T) {
	errObj := ScanError{
		Phase:   "scan",
		Message: "permission denied",
	}

	data, err := json.Marshal(errObj)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	want := `{"phase":"scan","message":"permission denied"}`
	if string(data) != want {
		t.Errorf("json.Marshal(ScanError) = %s, want %s", string(data), want)
	}
}
