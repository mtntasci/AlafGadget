package scanner

import (
	"cmp"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mtntasci/AlafGadget/internal/model"
)

// Options configures directory scanning behavior.
type Options struct {
	Excludes []string
}

// Result holds the scanned Project and any non-fatal scan errors encountered.
type Result struct {
	Project model.Project
	Errors  []model.ScanError
}

// Scanner performs read-only, symlink-safe directory traversal.
type Scanner struct {
	filter       *Filter
	detectBinary func(path string) (bool, error)
}

// New creates a new Scanner configured with opts.
func New(opts Options) *Scanner {
	return &Scanner{
		filter:       NewFilter(opts.Excludes),
		detectBinary: DetectBinary,
	}
}

// Scan is a convenience wrapper that creates a Scanner and scans rootPath.
func Scan(rootPath string, opts Options) (Result, error) {
	return New(opts).Scan(rootPath)
}

// Scan traverses rootPath in read-only mode, returning a deterministically ordered Project
// and any non-fatal ScanErrors encountered along the way.
// Fatal errors (such as an invalid or non-directory rootPath) return a non-nil error.
func (s *Scanner) Scan(rootPath string) (Result, error) {
	absRoot, err := filepath.Abs(rootPath)
	if err != nil {
		return Result{}, fmt.Errorf("resolve absolute root path: %w", err)
	}

	resolvedRoot, err := filepath.EvalSymlinks(absRoot)
	if err != nil {
		return Result{}, fmt.Errorf("resolve root path symlinks: %w", err)
	}

	rootInfo, err := os.Stat(resolvedRoot)
	if err != nil {
		return Result{}, fmt.Errorf("stat root path: %w", err)
	}
	if !rootInfo.IsDir() {
		return Result{}, fmt.Errorf("target path %q is not a directory", rootPath)
	}

	var (
		files  []model.FileEntry
		errors []model.ScanError
	)

	walkErr := filepath.WalkDir(resolvedRoot, func(currentPath string, d fs.DirEntry, err error) error {
		relOS, relErr := filepath.Rel(resolvedRoot, currentPath)
		if relErr != nil {
			errors = append(errors, model.ScanError{
				File:    filepath.ToSlash(currentPath),
				Phase:   "scan",
				Message: relErr.Error(),
			})
			return nil
		}

		if relOS == "." {
			if err != nil {
				errors = append(errors, model.ScanError{
					Phase:   "scan",
					Message: err.Error(),
				})
			}
			return nil
		}

		relSlash := filepath.ToSlash(relOS)

		if err != nil {
			errors = append(errors, model.ScanError{
				File:    relSlash,
				Phase:   "scan",
				Message: err.Error(),
			})
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}

		isDir := d.IsDir()
		if s.filter.ShouldExclude(relSlash, isDir) {
			if isDir {
				return fs.SkipDir
			}
			return nil
		}

		if isDir {
			return nil
		}

		// Handle symbolic links with root-boundary and loop protection.
		targetPath := currentPath
		var info fs.FileInfo
		if d.Type()&fs.ModeSymlink != 0 {
			resolvedTarget, symErr := filepath.EvalSymlinks(currentPath)
			if symErr != nil {
				// Skip broken or circular symlinks safely without aborting the scan.
				return nil
			}
			if !isWithinRoot(resolvedRoot, resolvedTarget) {
				// Prevent symlink escape outside the project root.
				return nil
			}
			targetInfo, statErr := os.Stat(resolvedTarget)
			if statErr != nil {
				errors = append(errors, model.ScanError{
					File:    relSlash,
					Phase:   "scan",
					Message: statErr.Error(),
				})
				return nil
			}
			if targetInfo.IsDir() {
				// Directory targets inside the root are already visited by WalkDir; skip to prevent loops/duplicates.
				return nil
			}
			targetPath = resolvedTarget
			info = targetInfo
		} else {
			var infoErr error
			info, infoErr = d.Info()
			if infoErr != nil {
				errors = append(errors, model.ScanError{
					File:    relSlash,
					Phase:   "scan",
					Message: infoErr.Error(),
				})
				return nil
			}
		}

		// Skip non-regular files such as sockets, named pipes, or devices.
		if !info.Mode().IsRegular() {
			return nil
		}

		isBinary, binErr := s.detectBinary(targetPath)
		if binErr != nil {
			errors = append(errors, model.ScanError{
				File:    relSlash,
				Phase:   "scan",
				Message: binErr.Error(),
			})
			return nil
		}

		files = append(files, model.FileEntry{
			RelPath:  relSlash,
			AbsPath:  targetPath,
			Size:     info.Size(),
			Mode:     info.Mode(),
			IsBinary: isBinary,
		})

		return nil
	})
	if walkErr != nil {
		return Result{}, fmt.Errorf("walk project directory: %w", walkErr)
	}

	slices.SortFunc(files, func(a, b model.FileEntry) int {
		return cmp.Compare(a.RelPath, b.RelPath)
	})

	fileIndex := make(map[string]model.FileEntry, len(files))
	for _, f := range files {
		fileIndex[f.RelPath] = f
	}

	proj := model.Project{
		RootPath:  resolvedRoot,
		Name:      filepath.Base(resolvedRoot),
		Files:     files,
		FileIndex: fileIndex,
	}

	return Result{
		Project: proj,
		Errors:  errors,
	}, nil
}

// isWithinRoot reports whether target is equal to or nested under root.
func isWithinRoot(root, target string) bool {
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false
	}
	if rel == "." {
		return true
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	return true
}
