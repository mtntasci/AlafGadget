package commands

import "context"

// ExitCommand cleanly terminates the interactive AlafGadget terminal application.
type ExitCommand struct{}

// NewExitCommand creates an ExitCommand.
func NewExitCommand() *ExitCommand { return &ExitCommand{} }

func (c *ExitCommand) Name() string        { return "exit" }
func (c *ExitCommand) Description() string { return "Exit the AlafGadget terminal application" }
func (c *ExitCommand) Usage() string       { return "exit" }

func (c *ExitCommand) Run(_ context.Context, _ []string, _ Env) (OutputBlock, error) {
	return OutputBlock{
		Title:      "Exit",
		Action:     ActionExit,
		StatusText: "Exiting AlafGadget",
	}, nil
}
