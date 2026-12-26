package engine

import (
	"context"
	"strings"
	"testing"

	"github.com/mtntasci/AlafGadget/internal/checks"
	"github.com/mtntasci/AlafGadget/internal/model"
)

type mockCheck struct {
	id    string
	name  string
	runFn func(ctx context.Context, proj model.Project) checks.Result
}

func (m mockCheck) ID() string   { return m.id }
func (m mockCheck) Name() string { return m.name }
func (m mockCheck) Run(ctx context.Context, proj model.Project) checks.Result {
	return m.runFn(ctx, proj)
}

func TestRegistryValidation(t *testing.T) {
	reg := NewRegistry()

	if err := reg.Register(nil); err == nil {
		t.Fatalf("expected error registering nil check")
	}
	if err := reg.Register(mockCheck{id: "", name: "empty"}); err == nil {
		t.Fatalf("expected error registering check with empty ID")
	}

	c1 := mockCheck{id: "secrets", name: "Secrets"}
	if err := reg.Register(c1); err != nil {
		t.Fatalf("unexpected error registering c1: %v", err)
	}
	if err := reg.Register(c1); err == nil {
		t.Fatalf("expected error registering duplicate check ID")
	}
}

func TestEnginePassFailUnknownAndPanicRecovery(t *testing.T) {
	reg := NewRegistry()
	err := reg.Register(
		mockCheck{
			id:   "pass-check",
			name: "Pass Check",
			runFn: func(ctx context.Context, proj model.Project) checks.Result {
				return checks.NewResult("pass-check", nil, nil)
			},
		},
		mockCheck{
			id:   "fail-check",
			name: "Fail Check",
			runFn: func(ctx context.Context, proj model.Project) checks.Result {
				return checks.NewResult("fail-check", []model.Finding{
					{
						CheckID:  "fail-check",
						RuleID:   "AG-LOW-001",
						Severity: model.SeverityLow,
						File:     "b.go",
						Line:     20,
						Column:   1,
					},
					{
						CheckID:  "fail-check",
						RuleID:   "AG-CRIT-001",
						Severity: model.SeverityCritical,
						File:     "z.go",
						Line:     1,
						Column:   1,
					},
				}, nil)
			},
		},
		mockCheck{
			id:   "unknown-check",
			name: "Unknown Check",
			runFn: func(ctx context.Context, proj model.Project) checks.Result {
				// Even if a check omits Status or Phase, the engine enforces UNKNOWN + phase="check".
				return checks.Result{
					CheckID: "unknown-check",
					Errors: []model.ScanError{
						{File: "broken.go", Message: "parse error"},
					},
				}
			},
		},
		mockCheck{
			id:   "panic-check",
			name: "Panic Check",
			runFn: func(ctx context.Context, proj model.Project) checks.Result {
				panic("unexpected nil dereference")
			},
		},
		mockCheck{
			id:   "after-panic-check",
			name: "After Panic Check",
			runFn: func(ctx context.Context, proj model.Project) checks.Result {
				return checks.NewResult("after-panic-check", []model.Finding{
					{
						CheckID:  "after-panic-check",
						RuleID:   "AG-HIGH-001",
						Severity: model.SeverityHigh,
						File:     "a.go",
						Line:     5,
						Column:   3,
					},
				}, nil)
			},
		},
	)
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	eng := New(reg)
	res := eng.Run(context.Background(), model.Project{Name: "demo"})

	if len(res.CheckResults) != 5 {
		t.Fatalf("expected 5 check results, got %d", len(res.CheckResults))
	}

	wantStatuses := []model.CheckStatus{
		model.StatusPass,
		model.StatusFail,
		model.StatusUnknown,
		model.StatusUnknown,
		model.StatusFail,
	}
	for i, want := range wantStatuses {
		if res.CheckResults[i].Status != want {
			t.Errorf("check[%d] (%s) status = %s, want %s", i, res.CheckResults[i].CheckID, res.CheckResults[i].Status, want)
		}
	}

	// Verify panic was captured as a ScanError.
	if len(res.Errors) != 2 {
		t.Fatalf("expected 2 errors (unknown + panic), got %d (%+v)", len(res.Errors), res.Errors)
	}
	if res.Errors[0].CheckID != "unknown-check" || res.Errors[0].Phase != "check" {
		t.Errorf("unexpected error[0]: %+v", res.Errors[0])
	}
	if res.Errors[1].CheckID != "panic-check" || !strings.Contains(res.Errors[1].Message, "unexpected nil dereference") {
		t.Errorf("unexpected panic error[1]: %+v", res.Errors[1])
	}

	// Verify deterministic sorting of merged findings: Critical -> High -> Low.
	if len(res.Findings) != 3 {
		t.Fatalf("expected 3 findings, got %d", len(res.Findings))
	}
	if res.Findings[0].Severity != model.SeverityCritical ||
		res.Findings[1].Severity != model.SeverityHigh ||
		res.Findings[2].Severity != model.SeverityLow {
		t.Errorf("findings not sorted deterministically: %+v", res.Findings)
	}
}
