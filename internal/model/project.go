package model

import "io/fs"

// FileEntry represents a single discovered file inside the target project.
type FileEntry struct {
	RelPath  string      // Normalized path relative to project root using forward slashes.
	AbsPath  string      // Absolute filesystem path used for reading file contents.
	Size     int64       // File size in bytes.
	Mode     fs.FileMode // File mode bits used for permission checks.
	IsBinary bool        // True if a NUL byte (\x00) was detected in the first 512 bytes.
}

// Project represents the scanned target project and its discovered metadata.
type Project struct {
	RootPath   string               // Resolved absolute path to the project root.
	Name       string               // Project display name derived from the root directory.
	TechStacks []string             // Detected technology stacks in consistent alphabetical order.
	Files      []FileEntry          // Discovered files sorted alphabetically by RelPath.
	FileIndex  map[string]FileEntry // Fast lookup map keyed by RelPath.
}
