// Package report builds filtered scan reports and renders them in JSON and terminal text formats.
package report

import (
	"time"

	"github.com/mtntasci/AlafGadget/internal/checks"
	"github.com/mtntasci/AlafGadget/internal/model"
)

// ToolName is the canonical CLI tool identifier emitted in reports.
const ToolName = "alafgadget"

// Summary holds aggregate scan counts and severity breakdowns.
type Summary struct {
	FilesScanned   int `json:"files_scanned"`
	ChecksExecuted int `json:"checks_executed"`
	ChecksPassed   int `json:"checks_passed"`
	ChecksFailed   int `json:"checks_failed"`
	ChecksUnknown  int `json:"checks_unknown"`
	Critical       int `json:"critical"`
	High           int `json:"high"`
	Medium         int `json:"medium"`
	Low            int `json:"low"`
	Info           int `json:"info"`
	TotalFindings  int `json:"total_findings"`
	FilteredOut    int `json:"filtered_out"`
	ErrorCount     int `json:"error_count"`
}

// CheckSummary captures the final status of a single executed check.
type CheckSummary struct {
	ID     string            `json:"id"`
	Status model.CheckStatus `json:"status"`
}

// Report is the canonical scan report structure used by both JSON and text reporters.
type Report struct {
	Tool        string            `json:"tool"`
	Version     string            `json:"version"`
	Project     string            `json:"project"`
	Target      string            `json:"-"`
	TechStacks  []string          `json:"-"`
	Status      model.CheckStatus `json:"status"`
	MinSeverity model.Severity    `json:"min_severity"`
	DurationMS  int64             `json:"duration_ms"`
	Summary     Summary           `json:"summary"`
	Checks      []CheckSummary    `json:"checks"`
	Findings    []model.Finding   `json:"findings"`
	Errors      []model.ScanError `json:"errors"`
}

// BuildInput groups all inputs required to construct a Report.
type BuildInput struct {
	Version      string
	Target       string
	Project      model.Project
	MinSeverity  model.Severity
	Duration     time.Duration
	CheckResults []checks.Result
	AllFindings  []model.Finding
	Errors       []model.ScanError
}

// FilterFindings returns only findings whose severity meets or exceeds minSeverity,
// along with the number of findings filtered out.
func FilterFindings(findings []model.Finding, minSeverity model.Severity) ([]model.Finding, int) {
	threshold := model.SeverityRank(minSeverity)
	visible := make([]model.Finding, 0, len(findings))
	filteredOut := 0

	for _, f := range findings {
		if model.SeverityRank(f.Severity) >= threshold {
			visible = append(visible, f)
		} else {
			filteredOut++
		}
	}

	return visible, filteredOut
}

// Build constructs a normalized, severity-filtered Report from scan and engine outputs.
func Build(in BuildInput) Report {
	minSev := in.MinSeverity
	if minSev == "" {
		minSev = model.SeverityInfo
	}

	sortedAll := make([]model.Finding, len(in.AllFindings))
	copy(sortedAll, in.AllFindings)
	model.SortFindings(sortedAll)

	visible, filteredOut := FilterFindings(sortedAll, minSev)

	checkSummaries := make([]CheckSummary, 0, len(in.CheckResults))
	passed, failed, unknown := 0, 0, 0
	for _, cr := range in.CheckResults {
		checkSummaries = append(checkSummaries, CheckSummary{
			ID:     cr.CheckID,
			Status: cr.Status,
		})
		switch cr.Status {
		case model.StatusPass:
			passed++
		case model.StatusFail:
			failed++
		case model.StatusUnknown:
			unknown++
		}
	}

	errs := make([]model.ScanError, len(in.Errors))
	copy(errs, in.Errors)

	summary := Summary{
		FilesScanned:   len(in.Project.Files),
		ChecksExecuted: len(in.CheckResults),
		ChecksPassed:   passed,
		ChecksFailed:   failed,
		ChecksUnknown:  unknown,
		TotalFindings:  len(visible),
		FilteredOut:    filteredOut,
		ErrorCount:     len(errs),
	}

	for _, f := range visible {
		switch f.Severity {
		case model.SeverityCritical:
			summary.Critical++
		case model.SeverityHigh:
			summary.High++
		case model.SeverityMedium:
			summary.Medium++
		case model.SeverityLow:
			summary.Low++
		case model.SeverityInfo:
			summary.Info++
		}
	}

	overallStatus := model.StatusPass
	if len(sortedAll) > 0 || failed > 0 {
		overallStatus = model.StatusFail
	} else if len(errs) > 0 || unknown > 0 {
		overallStatus = model.StatusUnknown
	}

	return Report{
		Tool:        ToolName,
		Version:     in.Version,
		Project:     in.Project.Name,
		Target:      in.Target,
		TechStacks:  in.Project.TechStacks,
		Status:      overallStatus,
		MinSeverity: minSev,
		DurationMS:  in.Duration.Milliseconds(),
		Summary:     summary,
		Checks:      checkSummaries,
		Findings:    visible,
		Errors:      errs,
	}
}
