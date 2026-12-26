package engine

import (
	"context"
	"fmt"

	"github.com/mtntasci/AlafGadget/internal/checks"
	"github.com/mtntasci/AlafGadget/internal/model"
)

// RunResult aggregates outcomes across all checks executed by the Engine.
type RunResult struct {
	CheckResults []checks.Result
	Findings     []model.Finding
	Errors       []model.ScanError
}

// Engine executes registered checks sequentially with panic recovery and consistent result ordering.
type Engine struct {
	registry *Registry
}

// New creates an Engine backed by registry.
func New(registry *Registry) *Engine {
	if registry == nil {
		registry = NewRegistry()
	}
	return &Engine{registry: registry}
}

// Run executes all registered checks against proj and returns consistently ordered results.
func (e *Engine) Run(ctx context.Context, proj model.Project) RunResult {
	registered := e.registry.All()
	out := RunResult{
		CheckResults: make([]checks.Result, 0, len(registered)),
	}

	for _, c := range registered {
		res := runSafe(ctx, c, proj)
		out.CheckResults = append(out.CheckResults, res)
		out.Findings = append(out.Findings, res.Findings...)
		out.Errors = append(out.Errors, res.Errors...)
	}

	model.SortFindings(out.Findings)
	return out
}

func runSafe(ctx context.Context, c checks.Check, proj model.Project) (res checks.Result) {
	defer func() {
		if r := recover(); r != nil {
			res = checks.Result{
				CheckID: c.ID(),
				Status:  model.StatusUnknown,
				Errors: []model.ScanError{
					{
						CheckID: c.ID(),
						Phase:   "check",
						Message: fmt.Sprintf("check panicked: %v", r),
					},
				},
			}
		}
	}()

	res = c.Run(ctx, proj)
	if res.CheckID == "" {
		res.CheckID = c.ID()
	}

	for i := range res.Errors {
		if res.Errors[i].CheckID == "" {
			res.Errors[i].CheckID = res.CheckID
		}
		if res.Errors[i].Phase == "" {
			res.Errors[i].Phase = "check"
		}
	}

	res.Status = checks.ComputeStatus(res.Findings, res.Errors)
	return res
}
