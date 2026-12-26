// Package engine orchestrates deterministic execution of registered checks.
package engine

import (
	"fmt"
	"slices"

	"github.com/mtntasci/AlafGadget/internal/checks"
)

// Registry maintains an ordered collection of checks to execute.
type Registry struct {
	checks []checks.Check
	byID   map[string]struct{}
}

// NewRegistry creates an empty check Registry.
func NewRegistry() *Registry {
	return &Registry{
		byID: make(map[string]struct{}),
	}
}

// Register adds one or more checks to the registry in registration order.
// It returns an error if a check is nil, has an empty ID, or duplicates an existing ID.
func (r *Registry) Register(items ...checks.Check) error {
	for _, c := range items {
		if c == nil {
			return fmt.Errorf("cannot register nil check")
		}
		id := c.ID()
		if id == "" {
			return fmt.Errorf("cannot register check with empty ID")
		}
		if _, exists := r.byID[id]; exists {
			return fmt.Errorf("duplicate check ID %q", id)
		}
		r.byID[id] = struct{}{}
		r.checks = append(r.checks, c)
	}
	return nil
}

// All returns a copy of all registered checks in registration order.
func (r *Registry) All() []checks.Check {
	return slices.Clone(r.checks)
}
