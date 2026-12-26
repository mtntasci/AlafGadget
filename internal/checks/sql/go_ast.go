// Package sql implements Check 2 (SQL Injection Detection: AG-SQL-001 through AG-SQL-003).
package sql

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/mtntasci/AlafGadget/internal/checks"
	"github.com/mtntasci/AlafGadget/internal/model"
)

const checkID = "sql"

// dbQueryMethods maps common database/sql and ORM method names to the argument index
// that holds the SQL query string.
var dbQueryMethods = map[string]int{
	"Query":           0,
	"QueryRow":        0,
	"Exec":            0,
	"Raw":             0,
	"QueryContext":    1,
	"QueryRowContext": 1,
	"ExecContext":     1,
}

// sqlStatementRe matches common SQL statement prefixes/clauses in string literals.
var sqlStatementRe = regexp.MustCompile(`(?i)\b(?:SELECT\b[\s\S]*\bFROM\b|INSERT\s+INTO\b|UPDATE\b[\s\S]*\bSET\b|DELETE\s+FROM\b)`)

// analyzeGoFile parses a Go source file with go/parser and inspects its AST for
// AG-SQL-001 (dynamic DB call query construction) and AG-SQL-002 (dynamic SQL string assignment).
func analyzeGoFile(entry model.FileEntry) ([]model.Finding, *model.ScanError) {
	src, err := os.ReadFile(entry.AbsPath)
	if err != nil {
		return nil, &model.ScanError{
			CheckID: checkID,
			File:    entry.RelPath,
			Phase:   "check",
			Message: err.Error(),
		}
	}

	fset := token.NewFileSet()
	file, parseErr := parser.ParseFile(fset, entry.AbsPath, src, 0)
	if parseErr != nil {
		return nil, &model.ScanError{
			CheckID: checkID,
			File:    entry.RelPath,
			Phase:   "check",
			Message: parseErr.Error(),
		}
	}

	lines := strings.Split(string(src), "\n")
	consts := collectConsts(file)
	reportedExprs := make(map[ast.Node]bool)

	var findings []model.Finding

	// First pass: detect AG-SQL-001 on direct DB method calls.
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}

		queryIdx, isDBMethod := dbQueryMethods[sel.Sel.Name]
		if !isDBMethod || len(call.Args) <= queryIdx {
			return true
		}

		queryArg := call.Args[queryIdx]
		if isDynamicQueryExpr(queryArg, consts) {
			reportedExprs[queryArg] = true
			pos := fset.Position(call.Pos())
			findings = append(findings, model.Finding{
				CheckID:     checkID,
				RuleID:      "AG-SQL-001",
				Severity:    model.SeverityHigh,
				File:        entry.RelPath,
				Line:        pos.Line,
				Column:      pos.Column,
				Title:       "Dynamic SQL query construction in database call",
				Description: "A database execution method receives a dynamically concatenated or fmt.Sprintf-formatted SQL query. Use parameterized placeholders instead.",
				Evidence:    lineEvidence(lines, pos.Line),
			})
		}

		return true
	})

	// Second pass: detect AG-SQL-002 on variable assignments building SQL strings dynamically.
	ast.Inspect(file, func(n ast.Node) bool {
		switch stmt := n.(type) {
		case *ast.AssignStmt:
			if stmt.Tok == token.ADD_ASSIGN && len(stmt.Lhs) == 1 && len(stmt.Rhs) == 1 {
				if !isStaticExpr(stmt.Rhs[0], consts) && looksLikeSQLIdent(stmt.Lhs[0]) {
					pos := fset.Position(stmt.Pos())
					findings = append(findings, model.Finding{
						CheckID:     checkID,
						RuleID:      "AG-SQL-002",
						Severity:    model.SeverityMedium,
						File:        entry.RelPath,
						Line:        pos.Line,
						Column:      pos.Column,
						Title:       "Dynamic string appended to SQL query variable",
						Description: "A runtime value is appended to a SQL query string variable. Prefer parameterized queries.",
						Evidence:    lineEvidence(lines, pos.Line),
					})
				}
				return true
			}

			for _, rhs := range stmt.Rhs {
				if reportedExprs[rhs] {
					continue
				}
				if isDynamicQueryExpr(rhs, consts) && containsSQLKeyword(rhs) {
					reportedExprs[rhs] = true
					pos := fset.Position(stmt.Pos())
					findings = append(findings, model.Finding{
						CheckID:     checkID,
						RuleID:      "AG-SQL-002",
						Severity:    model.SeverityMedium,
						File:        entry.RelPath,
						Line:        pos.Line,
						Column:      pos.Column,
						Title:       "Dynamic SQL query string construction",
						Description: "A SQL query string is constructed using dynamic concatenation or fmt.Sprintf. Use parameterized placeholders instead.",
						Evidence:    lineEvidence(lines, pos.Line),
					})
				}
			}

		case *ast.ValueSpec:
			for _, val := range stmt.Values {
				if reportedExprs[val] {
					continue
				}
				if isDynamicQueryExpr(val, consts) && containsSQLKeyword(val) {
					reportedExprs[val] = true
					pos := fset.Position(stmt.Pos())
					findings = append(findings, model.Finding{
						CheckID:     checkID,
						RuleID:      "AG-SQL-002",
						Severity:    model.SeverityMedium,
						File:        entry.RelPath,
						Line:        pos.Line,
						Column:      pos.Column,
						Title:       "Dynamic SQL query string construction",
						Description: "A SQL query string is constructed using dynamic concatenation or fmt.Sprintf. Use parameterized placeholders instead.",
						Evidence:    lineEvidence(lines, pos.Line),
					})
				}
			}
		}

		return true
	})

	return findings, nil
}

func collectConsts(file *ast.File) map[string]bool {
	consts := make(map[string]bool)
	ast.Inspect(file, func(n ast.Node) bool {
		gen, ok := n.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			return true
		}
		for _, spec := range gen.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for _, name := range vs.Names {
				consts[name.Name] = true
			}
		}
		return true
	})
	return consts
}

func isStaticExpr(expr ast.Expr, consts map[string]bool) bool {
	switch e := expr.(type) {
	case *ast.BasicLit:
		return e.Kind == token.STRING
	case *ast.Ident:
		return consts[e.Name]
	case *ast.ParenExpr:
		return isStaticExpr(e.X, consts)
	case *ast.BinaryExpr:
		if e.Op == token.ADD {
			return isStaticExpr(e.X, consts) && isStaticExpr(e.Y, consts)
		}
		return false
	default:
		return false
	}
}

func isDynamicQueryExpr(expr ast.Expr, consts map[string]bool) bool {
	for {
		paren, ok := expr.(*ast.ParenExpr)
		if !ok {
			break
		}
		expr = paren.X
	}

	switch e := expr.(type) {
	case *ast.BinaryExpr:
		return e.Op == token.ADD && !isStaticExpr(e, consts)
	case *ast.CallExpr:
		return isFmtSprintfWithDynamicArgs(e, consts)
	default:
		return false
	}
}

func isFmtSprintfWithDynamicArgs(call *ast.CallExpr, consts map[string]bool) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Sprintf" {
		return false
	}
	pkgIdent, ok := sel.X.(*ast.Ident)
	if !ok || pkgIdent.Name != "fmt" {
		return false
	}
	if len(call.Args) < 2 {
		return false
	}
	for _, arg := range call.Args[1:] {
		if !isStaticExpr(arg, consts) {
			return true
		}
	}
	return false
}

func containsSQLKeyword(expr ast.Expr) bool {
	var b strings.Builder
	ast.Inspect(expr, func(n ast.Node) bool {
		lit, ok := n.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		unquoted, err := strconv.Unquote(lit.Value)
		if err != nil {
			unquoted = lit.Value
		}
		b.WriteString(unquoted)
		b.WriteByte(' ')
		return true
	})
	return sqlStatementRe.MatchString(b.String())
}

func looksLikeSQLIdent(expr ast.Expr) bool {
	ident, ok := expr.(*ast.Ident)
	if !ok {
		return false
	}
	lower := strings.ToLower(ident.Name)
	return strings.Contains(lower, "query") || strings.Contains(lower, "sql")
}

func lineEvidence(lines []string, lineNum int) string {
	if lineNum < 1 || lineNum > len(lines) {
		return ""
	}
	return checks.TruncateEvidence(lines[lineNum-1])
}
