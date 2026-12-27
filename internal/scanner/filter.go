// Package scanner provides read-only directory traversal, filtering, binary detection,
// and streaming line readers for AlafGadget.
package scanner

import (
	"path"
	"path/filepath"
	"strings"
)

// DefaultExcludedDirs lists directory names skipped by default during project scanning.
var DefaultExcludedDirs = []string{
	".git",
	"node_modules",
	"vendor",
	"dist",
	"build",
	"coverage",
	".next",
	".cache",
	"tmp",
}

// DefaultExcludedFiles lists generated AlafGadget report files skipped by default
// so re-scanning a project never flags evidence inside a previous AlafGadget report.
var DefaultExcludedFiles = []string{
	"alafgadget-report.json",
}

// Filter decides whether a relative path should be excluded from scanning.
type Filter struct {
	defaultDirs  map[string]struct{}
	defaultFiles map[string]struct{}
	userPatterns []string
}

// NewFilter creates a Filter combining DefaultExcludedDirs, DefaultExcludedFiles,
// and user-supplied exclude patterns.
func NewFilter(userExcludes []string) *Filter {
	defaults := make(map[string]struct{}, len(DefaultExcludedDirs))
	for _, d := range DefaultExcludedDirs {
		defaults[d] = struct{}{}
	}

	defaultFiles := make(map[string]struct{}, len(DefaultExcludedFiles))
	for _, f := range DefaultExcludedFiles {
		defaultFiles[f] = struct{}{}
	}

	patterns := make([]string, 0, len(userExcludes))
	for _, raw := range userExcludes {
		norm := normalizePattern(raw)
		if norm != "" {
			patterns = append(patterns, norm)
		}
	}

	return &Filter{
		defaultDirs:  defaults,
		defaultFiles: defaultFiles,
		userPatterns: patterns,
	}
}

// ShouldExclude reports whether relPath should be excluded from scanning.
// relPath may use OS-native or forward-slash separators.
func (f *Filter) ShouldExclude(relPath string, isDir bool) bool {
	norm := normalizePattern(relPath)
	if norm == "" || norm == "." {
		return false
	}

	segments := strings.Split(norm, "/")
	for i, seg := range segments {
		// Only match default excluded directory names against directories or parent segments.
		if isDir || i < len(segments)-1 {
			if _, ok := f.defaultDirs[seg]; ok {
				return true
			}
		}
	}

	base := path.Base(norm)
	if !isDir {
		if _, ok := f.defaultFiles[base]; ok {
			return true
		}
	}
	for _, pat := range f.userPatterns {
		if matchUserPattern(pat, norm, base, segments) {
			return true
		}
	}

	return false
}

func normalizePattern(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	s = filepath.ToSlash(s)
	s = strings.TrimPrefix(s, "./")
	s = strings.TrimSuffix(s, "/")
	return s
}

func matchUserPattern(pat, normPath, base string, segments []string) bool {
	if normPath == pat || strings.HasPrefix(normPath, pat+"/") {
		return true
	}

	if matched, err := path.Match(pat, normPath); err == nil && matched {
		return true
	}

	// Patterns without path separators also match against the base name or individual segments.
	if !strings.Contains(pat, "/") {
		if matched, err := path.Match(pat, base); err == nil && matched {
			return true
		}
		if !hasGlobMeta(pat) {
			for _, seg := range segments {
				if seg == pat {
					return true
				}
			}
		}
	}

	return false
}

func hasGlobMeta(pattern string) bool {
	return strings.ContainsAny(pattern, "*?[")
}
