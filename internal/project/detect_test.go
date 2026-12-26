package project

import (
	"slices"
	"testing"

	"github.com/mtntasci/AlafGadget/internal/model"
)

func TestDetectStacksHybridProject(t *testing.T) {
	files := []model.FileEntry{
		{RelPath: "web/package.json"},
		{RelPath: "Dockerfile"},
		{RelPath: "go.mod"},
		{RelPath: "services/api/go.mod"},
		{RelPath: "README.md"},
	}

	got := DetectStacks(files)
	want := []string{"docker", "go", "nodejs"}
	if !slices.Equal(got, want) {
		t.Fatalf("DetectStacks() = %v, want %v", got, want)
	}
}

func TestDetectStacksAllSupportedStacks(t *testing.T) {
	files := []model.FileEntry{
		{RelPath: "go.mod"},
		{RelPath: "package.json"},
		{RelPath: "pyproject.toml"},
		{RelPath: "requirements.txt"},
		{RelPath: "Cargo.toml"},
		{RelPath: "composer.json"},
		{RelPath: "Gemfile"},
		{RelPath: "deploy/Dockerfile.prod"},
		{RelPath: "docker-compose.override.yaml"},
	}

	got := DetectStacks(files)
	want := []string{
		"docker",
		"docker-compose",
		"go",
		"nodejs",
		"php",
		"python",
		"ruby",
		"rust",
	}

	if !slices.Equal(got, want) {
		t.Fatalf("DetectStacks() = %v, want %v", got, want)
	}
}

func TestDetectStacksEmpty(t *testing.T) {
	got := DetectStacks([]model.FileEntry{{RelPath: "notes.txt"}})
	if len(got) != 0 {
		t.Fatalf("expected empty stack slice, got %v", got)
	}
}
