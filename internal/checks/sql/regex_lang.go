package sql

import (
	"path"
	"regexp"
	"strings"

	"github.com/mtntasci/AlafGadget/internal/checks"
	"github.com/mtntasci/AlafGadget/internal/model"
	"github.com/mtntasci/AlafGadget/internal/scanner"
)

const (
	sqlVerbDouble = `(?:SELECT\b[^"\r\n]*\bFROM\b|INSERT\s+INTO\b|UPDATE\b[^"\r\n]*\bSET\b|DELETE\s+FROM\b)`
	sqlVerbSingle = `(?:SELECT\b[^'\r\n]*\bFROM\b|INSERT\s+INTO\b|UPDATE\b[^'\r\n]*\bSET\b|DELETE\s+FROM\b)`
	sqlVerbBack   = "(?:SELECT\\b[^`\\r\\n]*\\bFROM\\b|INSERT\\s+INTO\\b|UPDATE\\b[^`\\r\\n]*\\bSET\\b|DELETE\\s+FROM\\b)"

	quotedSQLString = `(?:"[^"\r\n]*\b` + sqlVerbDouble + `[^"\r\n]*"|'[^'\r\n]*\b` + sqlVerbSingle + `[^'\r\n]*')`
)

var (
	// JS/TS template literal interpolation: `SELECT * FROM users WHERE id = ${id}`
	jsTemplateSQLRe = regexp.MustCompile("(?i)`[^`]*\\b" + sqlVerbBack + "[^`]*\\$\\{[^}]+\\}[^`]*`")
	// JS/TS/Python/Ruby string concatenation with +: "SELECT * FROM users WHERE id = '" + userId
	plusConcatSQLRe = regexp.MustCompile(`(?i)` + quotedSQLString + `\s*\+\s*[A-Za-z_$][A-Za-z0-9_$.()\[\]]*`)

	// Python f-string interpolation: f"SELECT * FROM users WHERE id = {user_id}"
	pyFStringSQLRe = regexp.MustCompile(`(?i)\bf(?:"[^"\r\n]*\b` + sqlVerbDouble + `[^"\r\n]*\{[^}]+\}[^"\r\n]*"|'[^'\r\n]*\b` + sqlVerbSingle + `[^'\r\n]*\{[^}]+\}[^'\r\n]*')`)
	// Python .format() interpolation: "SELECT * FROM users WHERE id = '{}'".format(user_id)
	pyFormatSQLRe = regexp.MustCompile(`(?i)` + quotedSQLString + `\s*\.format\s*\(`)
	// Python % string formatting: "SELECT * FROM users WHERE id = %s" % user_id
	pyPercentSQLRe = regexp.MustCompile(`(?i)` + quotedSQLString + `\s*%\s*(?:\(|[A-Za-z_])`)

	// PHP double-quoted interpolation: "SELECT * FROM users WHERE id = $id" or "{$id}"
	phpInterpSQLRe = regexp.MustCompile(`(?i)"[^"\r\n]*\b` + sqlVerbDouble + `[^"\r\n]*(?:\{\$[A-Za-z_][A-Za-z0-9_\[\]'"]*\}|\$[A-Za-z_][A-Za-z0-9_]*)[^"\r\n]*"`)
	// PHP dot concatenation: "SELECT * FROM users WHERE id = '" . $id
	phpConcatSQLRe = regexp.MustCompile(`(?i)` + quotedSQLString + `\s*\.\s*\$[A-Za-z_][A-Za-z0-9_\[\]'"]*`)

	// Ruby string interpolation: "SELECT * FROM users WHERE id = #{id}"
	rubyInterpSQLRe = regexp.MustCompile(`(?i)"[^"\r\n]*\b` + sqlVerbDouble + `[^"\r\n]*#\{[^}]+\}[^"\r\n]*"`)
)

func polyglotPatternsForExt(ext string) []*regexp.Regexp {
	switch strings.ToLower(ext) {
	case ".js", ".jsx", ".ts", ".tsx", ".mjs", ".cjs":
		return []*regexp.Regexp{jsTemplateSQLRe, plusConcatSQLRe}
	case ".py":
		return []*regexp.Regexp{pyFStringSQLRe, pyFormatSQLRe, pyPercentSQLRe, plusConcatSQLRe}
	case ".php":
		return []*regexp.Regexp{phpInterpSQLRe, phpConcatSQLRe}
	case ".rb":
		return []*regexp.Regexp{rubyInterpSQLRe, plusConcatSQLRe}
	default:
		return nil
	}
}

func analyzePolyglotFile(entry model.FileEntry) ([]model.Finding, *model.ScanError) {
	patterns := polyglotPatternsForExt(path.Ext(entry.RelPath))
	if len(patterns) == 0 {
		return nil, nil
	}

	var findings []model.Finding
	err := scanner.StreamLines(entry.AbsPath, func(lineNum int, line string) error {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || isPolyglotComment(trimmed) {
			return nil
		}

		for _, re := range patterns {
			if loc := re.FindStringIndex(line); loc != nil {
				findings = append(findings, model.Finding{
					CheckID:     checkID,
					RuleID:      "AG-SQL-003",
					Severity:    model.SeverityHigh,
					File:        entry.RelPath,
					Line:        lineNum,
					Column:      loc[0] + 1,
					Title:       "Dynamic SQL query interpolation or concatenation",
					Description: "A SQL query string interpolates or concatenates variables directly. Use parameterized queries instead.",
					Evidence:    checks.TruncateEvidence(line),
				})
				break
			}
		}
		return nil
	})
	if err != nil {
		return nil, &model.ScanError{
			CheckID: checkID,
			File:    entry.RelPath,
			Phase:   "check",
			Message: err.Error(),
		}
	}

	return findings, nil
}

func isPolyglotComment(trimmed string) bool {
	return strings.HasPrefix(trimmed, "//") ||
		strings.HasPrefix(trimmed, "#") ||
		strings.HasPrefix(trimmed, "/*") ||
		strings.HasPrefix(trimmed, "*")
}
