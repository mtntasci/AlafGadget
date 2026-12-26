// Package checks defines the Check interface and shared helpers for security inspection modules.
package checks

import (
	"context"

	"github.com/mtntasci/AlafGadget/internal/model"
)

// Result represents the outcome of executing a single Check against a Project.
type Result struct {
	CheckID  string
	Status   model.CheckStatus
	Findings []model.Finding
	Errors   []model.ScanError
}

// ComputeStatus derives the check status according to the specification:
//   - FAIL when at least one finding is reported
//   - UNKNOWN when no findings exist but at least one scan error occurred
//   - PASS otherwise
func ComputeStatus(findings []model.Finding, errs []model.ScanError) model.CheckStatus {
	if len(findings) > 0 {
		return model.StatusFail
	}
	if len(errs) > 0 {
		return model.StatusUnknown
	}
	return model.StatusPass
}

// NewResult constructs a Result with Status automatically derived from findings and errs.
func NewResult(checkID string, findings []model.Finding, errs []model.ScanError) Result {
	return Result{
		CheckID:  checkID,
		Status:   ComputeStatus(findings, errs),
		Findings: findings,
		Errors:   errs,
	}
}

// Check is implemented by each independent security or configuration inspection module.
type Check interface {
	ID() string
	Name() string
	Run(ctx context.Context, proj model.Project) Result
}
