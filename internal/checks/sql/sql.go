package sql

import (
	"context"
	"path"
	"strings"

	"github.com/mtntasci/AlafGadget/internal/checks"
	"github.com/mtntasci/AlafGadget/internal/model"
)

// Check detects SQL injection risks across Go (AST) and polyglot languages (JS/TS, Python, PHP, Ruby).
type Check struct{}

// New creates a new SQL Injection Detection check.
func New() *Check {
	return &Check{}
}

// ID returns the unique identifier of this check.
func (c *Check) ID() string { return checkID }

// Name returns the human-readable name of this check.
func (c *Check) Name() string { return "SQL Injection Detection" }

// Run inspects Go source files via Go AST and supported scripting languages via regex patterns.
func (c *Check) Run(ctx context.Context, proj model.Project) checks.Result {
	var (
		findings []model.Finding
		errs     []model.ScanError
	)

	for _, f := range proj.Files {
		if ctx.Err() != nil {
			break
		}
		if f.IsBinary {
			continue
		}

		ext := strings.ToLower(path.Ext(f.RelPath))
		var (
			fileFindings []model.Finding
			scanErr      *model.ScanError
		)

		switch ext {
		case ".go":
			fileFindings, scanErr = analyzeGoFile(f)
		case ".js", ".jsx", ".ts", ".tsx", ".mjs", ".cjs", ".py", ".php", ".rb":
			fileFindings, scanErr = analyzePolyglotFile(f)
		default:
			continue
		}

		if scanErr != nil {
			errs = append(errs, *scanErr)
		}
		if len(fileFindings) > 0 {
			findings = append(findings, fileFindings...)
		}
	}

	return checks.NewResult(checkID, findings, errs)
}
