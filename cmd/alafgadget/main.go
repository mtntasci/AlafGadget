// Package main is the entry point for the AlafGadget CLI.
package main

import (
	"os"

	"github.com/mtntasci/AlafGadget/internal/app"
)

func main() {
	os.Exit(app.Run(os.Args[1:]))
}
