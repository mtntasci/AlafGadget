package ui

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// Spinner renders a lightweight single-line progress indicator for interactive TTY sessions.
// When disabled (non-TTY, --no-color, or --format json), Start and Stop are no-ops.
type Spinner struct {
	w       io.Writer
	message string
	enabled bool

	mu     sync.Mutex
	stopCh chan struct{}
	doneCh chan struct{}
	active bool
}

// NewSpinner creates a Spinner targeting w.
func NewSpinner(w io.Writer, message string, enabled bool) *Spinner {
	return &Spinner{
		w:       w,
		message: message,
		enabled: enabled && w != nil,
	}
}

// Start begins animating the spinner in a background goroutine if enabled.
func (s *Spinner) Start() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.enabled || s.active {
		return
	}

	s.stopCh = make(chan struct{})
	s.doneCh = make(chan struct{})
	s.active = true

	go func() {
		defer close(s.doneCh)
		ticker := time.NewTicker(80 * time.Millisecond)
		defer ticker.Stop()

		clearLine := "\r" + strings.Repeat(" ", utf8.RuneCountInString(s.message)+4) + "\r"
		idx := 0
		fmt.Fprintf(s.w, "\r%s %s", spinnerFrames[idx], s.message)
		for {
			select {
			case <-s.stopCh:
				// Overwrite the spinner line with spaces and return to column 0
				// so legacy Windows consoles never print literal ANSI escape sequences.
				fmt.Fprint(s.w, clearLine)
				return
			case <-ticker.C:
				idx = (idx + 1) % len(spinnerFrames)
				fmt.Fprintf(s.w, "\r%s %s", spinnerFrames[idx], s.message)
			}
		}
	}()
}

// Stop terminates the spinner animation and clears the terminal line.
func (s *Spinner) Stop() {
	s.mu.Lock()
	if !s.active {
		s.mu.Unlock()
		return
	}
	s.active = false
	close(s.stopCh)
	done := s.doneCh
	s.mu.Unlock()

	<-done
}
