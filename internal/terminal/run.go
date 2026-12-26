// Package terminal implements the standalone Bubble Tea terminal application for AlafGadget.
package terminal

import (
	"fmt"
	"io"
)

// AppConfig holds startup configuration for the interactive AlafGadget TUI application.
type AppConfig struct {
	Version string
	WorkDir string
	Stdout  io.Writer
	Stderr  io.Writer
}

// RunApp launches the standalone interactive terminal application.
// Full Bubble Tea UI is wired in Section 5.
func RunApp(cfg AppConfig) error {
	if cfg.Stdout != nil {
		fmt.Fprintf(cfg.Stdout, "AlafGadget v%s interactive mode (%s)\n", cfg.Version, cfg.WorkDir)
	}
	return nil
}
