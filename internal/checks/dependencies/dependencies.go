// Package dependencies implements Check 6 (Dependency Configuration: AG-DEP-001 through AG-DEP-004).
package dependencies

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
	"golang.org/x/mod/modfile"

	"github.com/mtntasci/AlafGadget/internal/checks"
	"github.com/mtntasci/AlafGadget/internal/model"
	"github.com/mtntasci/AlafGadget/internal/scanner"
)

const checkID = "dependencies"

// Check inspects Go, Node.js, and Python dependency manifests and lockfiles for
// local replace leaks, unpinned or insecure dependency specs, and missing lockfiles.
type Check struct{}

// New creates a new Dependency Configuration check.
func New() *Check {
	return &Check{}
}

// ID returns the unique identifier of this check.
func (c *Check) ID() string { return checkID }

// Name returns the human-readable name of this check.
func (c *Check) Name() string { return "Dependency Configuration" }

// Run inspects supported dependency manifests across the project.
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

		base := path.Base(f.RelPath)
		lowerBase := strings.ToLower(base)

		var (
			ff      []model.Finding
			scanErr *model.ScanError
		)

		switch {
		case base == "go.mod":
			ff, scanErr = analyzeGoMod(f, proj)
		case base == "package.json":
			ff, scanErr = analyzePackageJSON(f, proj)
		case lowerBase == "requirements.txt" || (strings.HasPrefix(lowerBase, "requirements") && strings.HasSuffix(lowerBase, ".txt")):
			ff, scanErr = analyzeRequirementsTxt(f)
		case base == "pyproject.toml":
			ff, scanErr = analyzePyprojectToml(f)
		default:
			continue
		}

		if scanErr != nil {
			errs = append(errs, *scanErr)
		}
		findings = append(findings, ff...)
	}

	return checks.NewResult(checkID, findings, errs)
}

func analyzeGoMod(entry model.FileEntry, proj model.Project) ([]model.Finding, *model.ScanError) {
	data, err := os.ReadFile(entry.AbsPath)
	if err != nil {
		return nil, &model.ScanError{CheckID: checkID, File: entry.RelPath, Phase: "check", Message: err.Error()}
	}

	mf, err := modfile.Parse(entry.RelPath, data, nil)
	if err != nil {
		return nil, &model.ScanError{CheckID: checkID, File: entry.RelPath, Phase: "check", Message: err.Error()}
	}

	var findings []model.Finding

	// AG-DEP-001: Local filesystem replace directives in go.mod.
	for _, rep := range mf.Replace {
		if rep.New.Version == "" && isLocalReplacePath(rep.New.Path) {
			line := 1
			if rep.Syntax != nil {
				line = rep.Syntax.Start.Line
			}
			findings = append(findings, model.Finding{
				CheckID:     checkID,
				RuleID:      "AG-DEP-001",
				Severity:    model.SeverityMedium,
				File:        entry.RelPath,
				Line:        line,
				Column:      1,
				Title:       "Local filesystem replace directive in go.mod",
				Description: "A go.mod replace directive points to a local path, which breaks reproducible builds outside the developer's machine.",
				Evidence:    fmt.Sprintf("replace %s => %s", rep.Old.Path, rep.New.Path),
			})
		}
	}

	// AG-DEP-004: Missing go.sum when external dependencies exist.
	if len(mf.Require) > 0 {
		goSumPath := siblingPath(entry.RelPath, "go.sum")
		if _, ok := proj.FileIndex[goSumPath]; !ok {
			findings = append(findings, model.Finding{
				CheckID:     checkID,
				RuleID:      "AG-DEP-004",
				Severity:    model.SeverityLow,
				File:        entry.RelPath,
				Line:        1,
				Column:      1,
				Title:       "Missing go.sum lockfile for Go module",
				Description: "go.mod declares external dependencies but no corresponding go.sum checksum file was found.",
				Evidence:    "missing " + goSumPath,
			})
		}
	}

	return findings, nil
}

func isLocalReplacePath(p string) bool {
	return strings.HasPrefix(p, "./") ||
		strings.HasPrefix(p, "../") ||
		strings.HasPrefix(p, "/") ||
		modfile.IsDirectoryPath(p)
}

type packageJSON struct {
	Dependencies         map[string]string `json:"dependencies"`
	DevDependencies      map[string]string `json:"devDependencies"`
	OptionalDependencies map[string]string `json:"optionalDependencies"`
	PeerDependencies     map[string]string `json:"peerDependencies"`
}

func analyzePackageJSON(entry model.FileEntry, proj model.Project) ([]model.Finding, *model.ScanError) {
	data, err := os.ReadFile(entry.AbsPath)
	if err != nil {
		return nil, &model.ScanError{CheckID: checkID, File: entry.RelPath, Phase: "check", Message: err.Error()}
	}

	var pkg packageJSON
	if err := json.Unmarshal(data, &pkg); err != nil {
		return nil, &model.ScanError{CheckID: checkID, File: entry.RelPath, Phase: "check", Message: err.Error()}
	}

	var findings []model.Finding
	sections := []struct {
		name string
		deps map[string]string
	}{
		{"dependencies", pkg.Dependencies},
		{"devDependencies", pkg.DevDependencies},
		{"optionalDependencies", pkg.OptionalDependencies},
		{"peerDependencies", pkg.PeerDependencies},
	}

	totalDeps := 0
	for _, sec := range sections {
		if len(sec.deps) == 0 {
			continue
		}
		totalDeps += len(sec.deps)

		names := make([]string, 0, len(sec.deps))
		for name := range sec.deps {
			names = append(names, name)
		}
		slices.Sort(names)

		for _, name := range names {
			ver := strings.TrimSpace(sec.deps[name])
			if isInsecureNodeVersion(ver) {
				findings = append(findings, model.Finding{
					CheckID:     checkID,
					RuleID:      "AG-DEP-002",
					Severity:    model.SeverityHigh,
					File:        entry.RelPath,
					Line:        1,
					Column:      1,
					Title:       "Unpinned or insecure Node.js dependency (" + name + ")",
					Description: "Using '*', 'latest', empty versions, or unencrypted http:// / git:// URLs introduces supply-chain risk.",
					Evidence:    fmt.Sprintf("%s.%s: %q", sec.name, name, ver),
				})
			}
		}
	}

	// AG-DEP-004: Missing Node.js lockfile when dependencies are declared.
	if totalDeps > 0 && !hasNodeLockfile(entry.RelPath, proj) {
		findings = append(findings, model.Finding{
			CheckID:     checkID,
			RuleID:      "AG-DEP-004",
			Severity:    model.SeverityLow,
			File:        entry.RelPath,
			Line:        1,
			Column:      1,
			Title:       "Missing Node.js lockfile",
			Description: "package.json declares dependencies but no package-lock.json, yarn.lock, pnpm-lock.yaml, or bun lockfile was found.",
			Evidence:    entry.RelPath + " (no lockfile in directory)",
		})
	}

	return findings, nil
}

func isInsecureNodeVersion(ver string) bool {
	lower := strings.ToLower(ver)
	return lower == "" ||
		lower == "*" ||
		lower == "latest" ||
		strings.HasPrefix(lower, "http://") ||
		strings.HasPrefix(lower, "git://")
}

func hasNodeLockfile(pkgRelPath string, proj model.Project) bool {
	lockfiles := []string{"package-lock.json", "yarn.lock", "pnpm-lock.yaml", "bun.lockb", "bun.lock"}
	for _, lf := range lockfiles {
		if _, ok := proj.FileIndex[siblingPath(pkgRelPath, lf)]; ok {
			return true
		}
	}
	return false
}

func analyzeRequirementsTxt(entry model.FileEntry) ([]model.Finding, *model.ScanError) {
	var findings []model.Finding

	err := scanner.StreamLines(entry.AbsPath, func(lineNum int, line string) error {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "-") {
			return nil
		}
		// Strip inline comments.
		if idx := strings.Index(trimmed, " #"); idx >= 0 {
			trimmed = strings.TrimSpace(trimmed[:idx])
		}
		if trimmed == "" {
			return nil
		}

		if !isPinnedPythonSpec(trimmed) {
			findings = append(findings, model.Finding{
				CheckID:     checkID,
				RuleID:      "AG-DEP-003",
				Severity:    model.SeverityLow,
				File:        entry.RelPath,
				Line:        lineNum,
				Column:      1,
				Title:       "Unpinned Python dependency in requirements file",
				Description: "Pin Python dependencies to exact versions (==) for reproducible builds.",
				Evidence:    checks.TruncateEvidence(trimmed),
			})
		}
		return nil
	})
	if err != nil {
		return nil, &model.ScanError{CheckID: checkID, File: entry.RelPath, Phase: "check", Message: err.Error()}
	}

	return findings, nil
}

type pyprojectDoc struct {
	Project struct {
		Dependencies []string `toml:"dependencies"`
	} `toml:"project"`
	Tool struct {
		Poetry struct {
			Dependencies map[string]any `toml:"dependencies"`
		} `toml:"poetry"`
	} `toml:"tool"`
}

func analyzePyprojectToml(entry model.FileEntry) ([]model.Finding, *model.ScanError) {
	data, err := os.ReadFile(entry.AbsPath)
	if err != nil {
		return nil, &model.ScanError{CheckID: checkID, File: entry.RelPath, Phase: "check", Message: err.Error()}
	}

	var doc pyprojectDoc
	if err := toml.Unmarshal(data, &doc); err != nil {
		return nil, &model.ScanError{CheckID: checkID, File: entry.RelPath, Phase: "check", Message: err.Error()}
	}

	var findings []model.Finding

	for _, spec := range doc.Project.Dependencies {
		trimmed := strings.TrimSpace(spec)
		if trimmed == "" {
			continue
		}
		if !isPinnedPythonSpec(trimmed) {
			findings = append(findings, model.Finding{
				CheckID:     checkID,
				RuleID:      "AG-DEP-003",
				Severity:    model.SeverityLow,
				File:        entry.RelPath,
				Line:        1,
				Column:      1,
				Title:       "Unpinned Python dependency in pyproject.toml",
				Description: "Pin Python dependencies to exact versions (==) for reproducible builds.",
				Evidence:    checks.TruncateEvidence(trimmed),
			})
		}
	}

	if len(doc.Tool.Poetry.Dependencies) > 0 {
		names := make([]string, 0, len(doc.Tool.Poetry.Dependencies))
		for k := range doc.Tool.Poetry.Dependencies {
			if strings.EqualFold(k, "python") {
				continue
			}
			names = append(names, k)
		}
		slices.Sort(names)

		for _, name := range names {
			rawVal := doc.Tool.Poetry.Dependencies[name]
			ver, ok := rawVal.(string)
			if !ok {
				continue
			}
			trimmed := strings.TrimSpace(ver)
			if trimmed == "" || strings.HasPrefix(trimmed, "^") || strings.HasPrefix(trimmed, "~") || strings.ContainsAny(trimmed, "*><") {
				findings = append(findings, model.Finding{
					CheckID:     checkID,
					RuleID:      "AG-DEP-003",
					Severity:    model.SeverityLow,
					File:        entry.RelPath,
					Line:        1,
					Column:      1,
					Title:       "Unpinned Poetry dependency in pyproject.toml (" + name + ")",
					Description: "Pin Python dependencies to exact versions for reproducible builds.",
					Evidence:    fmt.Sprintf("%s = %q", name, trimmed),
				})
			}
		}
	}

	return findings, nil
}

func isPinnedPythonSpec(spec string) bool {
	return strings.Contains(spec, "==") || strings.Contains(spec, "===")
}

func siblingPath(relPath, fileName string) string {
	dir := path.Dir(relPath)
	if dir == "." || dir == "" {
		return fileName
	}
	return dir + "/" + fileName
}
