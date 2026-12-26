// Package model defines shared domain types used across AlafGadget packages.
package model

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Severity represents the impact level of a finding.
type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityHigh     Severity = "high"
	SeverityMedium   Severity = "medium"
	SeverityLow      Severity = "low"
	SeverityInfo     Severity = "info"
)

// SeverityRank returns the numeric weight of a severity for sorting and threshold comparisons.
// Higher values indicate more severe findings: critical=5, high=4, medium=3, low=2, info=1.
func SeverityRank(s Severity) int {
	switch s {
	case SeverityCritical:
		return 5
	case SeverityHigh:
		return 4
	case SeverityMedium:
		return 3
	case SeverityLow:
		return 2
	case SeverityInfo:
		return 1
	default:
		return 0
	}
}

// Rank returns the numeric weight of the severity.
func (s Severity) Rank() int {
	return SeverityRank(s)
}

// ParseSeverity parses a case-insensitive severity string into a Severity value.
func ParseSeverity(raw string) (Severity, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case string(SeverityCritical):
		return SeverityCritical, nil
	case string(SeverityHigh):
		return SeverityHigh, nil
	case string(SeverityMedium):
		return SeverityMedium, nil
	case string(SeverityLow):
		return SeverityLow, nil
	case string(SeverityInfo):
		return SeverityInfo, nil
	default:
		return "", fmt.Errorf("invalid severity %q: expected one of critical, high, medium, low, info", raw)
	}
}

// CheckStatus represents the execution outcome of a single check or an overall scan.
type CheckStatus string

const (
	StatusPass    CheckStatus = "PASS"
	StatusFail    CheckStatus = "FAIL"
	StatusUnknown CheckStatus = "UNKNOWN"
)

// Finding describes a single security or configuration issue detected during a scan.
type Finding struct {
	CheckID     string   `json:"check_id"`
	RuleID      string   `json:"rule_id"`
	Severity    Severity `json:"severity"`
	File        string   `json:"file"`
	Line        int      `json:"line"`
	Column      int      `json:"column"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Evidence    string   `json:"evidence"`
}

// ScanError records a non-fatal error encountered while scanning, detecting, or running a check.
type ScanError struct {
	CheckID string `json:"check_id,omitempty"`
	File    string `json:"file,omitempty"`
	Phase   string `json:"phase"`
	Message string `json:"message"`
}

// CompareFindings provides a consistent, reproducible ordering for findings:
// 1. SeverityRank descending (critical -> info)
// 2. File ascending
// 3. Line ascending
// 4. Column ascending
// 5. RuleID ascending
// Secondary tie-breakers (CheckID, Title, Evidence) ensure consistent ordering.
func CompareFindings(a, b Finding) int {
	if c := cmp.Compare(SeverityRank(b.Severity), SeverityRank(a.Severity)); c != 0 {
		return c
	}
	if c := cmp.Compare(a.File, b.File); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Line, b.Line); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Column, b.Column); c != 0 {
		return c
	}
	if c := cmp.Compare(a.RuleID, b.RuleID); c != 0 {
		return c
	}
	if c := cmp.Compare(a.CheckID, b.CheckID); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Title, b.Title); c != 0 {
		return c
	}
	return cmp.Compare(a.Evidence, b.Evidence)
}

// SortFindings sorts a slice of findings in place using CompareFindings.
func SortFindings(findings []Finding) {
	slices.SortFunc(findings, CompareFindings)
}
