package commands

import "context"

// ClearCommand resets the viewport output and returns to the welcome dashboard.
type ClearCommand struct{}

// NewClearCommand creates a ClearCommand.
func NewClearCommand() *ClearCommand { return &ClearCommand{} }

func (c *ClearCommand) Name() string        { return "clear" }
func (c *ClearCommand) Description() string { return "Clear output history and return to dashboard" }
func (c *ClearCommand) Usage() string       { return "clear" }

func (c *ClearCommand) Run(_ context.Context, _ []string, _ Env) (OutputBlock, error) {
	return OutputBlock{
		Title:      "Clear",
		Action:     ActionClear,
		StatusText: "Dashboard restored",
	}, nil
}
