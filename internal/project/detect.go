// Package project identifies technology stacks present in a scanned repository.
package project

import (
	"path"
	"slices"
	"strings"

	"github.com/mtntasci/AlafGadget/internal/model"
)

// DetectStacks inspects the discovered files and returns a deterministically sorted,
// deduplicated list of detected technology stacks.
func DetectStacks(files []model.FileEntry) []string {
	found := make(map[string]struct{})

	for _, f := range files {
		base := path.Base(f.RelPath)
		lowerBase := strings.ToLower(base)

		switch {
		case base == "go.mod":
			found["go"] = struct{}{}
		case base == "package.json":
			found["nodejs"] = struct{}{}
		case base == "requirements.txt" || base == "pyproject.toml":
			found["python"] = struct{}{}
		case base == "Cargo.toml":
			found["rust"] = struct{}{}
		case base == "composer.json":
			found["php"] = struct{}{}
		case base == "Gemfile":
			found["ruby"] = struct{}{}
		case isDockerfile(base):
			found["docker"] = struct{}{}
		case isDockerCompose(lowerBase):
			found["docker-compose"] = struct{}{}
		}
	}

	stacks := make([]string, 0, len(found))
	for stack := range found {
		stacks = append(stacks, stack)
	}
	slices.Sort(stacks)
	return stacks
}

func isDockerfile(base string) bool {
	return base == "Dockerfile" ||
		strings.HasPrefix(base, "Dockerfile.") ||
		strings.HasSuffix(base, ".Dockerfile")
}

func isDockerCompose(lowerBase string) bool {
	if lowerBase == "compose.yml" || lowerBase == "compose.yaml" {
		return true
	}
	if strings.HasPrefix(lowerBase, "docker-compose") &&
		(strings.HasSuffix(lowerBase, ".yml") || strings.HasSuffix(lowerBase, ".yaml")) {
		return true
	}
	return false
}
