package terminal

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// Prompt wraps bubbles/textinput with session command history and Tab autocomplete.
type Prompt struct {
	input   textinput.Model
	history []string
	histIdx int
	draft   string
}

// NewPrompt creates a focused `gadget > ` command prompt.
func NewPrompt(theme TUITheme) Prompt {
	ti := textinput.New()
	ti.Prompt = theme.PromptPrefix.Render("gadget > ")
	ti.Placeholder = "Type a command (scan, export, info, advisories, help, clear, exit)..."
	ti.Focus()
	ti.CharLimit = 512
	ti.Width = 60

	return Prompt{
		input:   ti,
		histIdx: -1,
	}
}

// SetWidth adjusts the input width cleanly on terminal resize.
func (p *Prompt) SetWidth(w int) {
	inner := w - 16
	if inner < 20 {
		inner = 20
	}
	p.input.Width = inner
}

// Value returns the current trimmed text in the prompt.
func (p *Prompt) Value() string {
	return strings.TrimSpace(p.input.Value())
}

// SetValue replaces the prompt text and moves the cursor to the end.
func (p *Prompt) SetValue(val string) {
	p.input.SetValue(val)
	p.input.CursorEnd()
}

// Reset clears the prompt text and resets history browsing state.
func (p *Prompt) Reset() {
	p.input.SetValue("")
	p.histIdx = -1
	p.draft = ""
}

// AddHistory records a non-empty command in session history, deduplicating consecutive repeats.
func (p *Prompt) AddHistory(cmd string) {
	trimmed := strings.TrimSpace(cmd)
	if trimmed == "" {
		return
	}
	if len(p.history) == 0 || p.history[len(p.history)-1] != trimmed {
		p.history = append(p.history, trimmed)
	}
	p.histIdx = -1
	p.draft = ""
}

// PrevHistory moves backwards through session command history (Up arrow).
func (p *Prompt) PrevHistory() {
	if len(p.history) == 0 {
		return
	}
	if p.histIdx == -1 {
		p.draft = p.input.Value()
		p.histIdx = len(p.history) - 1
	} else if p.histIdx > 0 {
		p.histIdx--
	}
	p.SetValue(p.history[p.histIdx])
}

// NextHistory moves forwards through session command history (Down arrow).
func (p *Prompt) NextHistory() {
	if p.histIdx == -1 {
		return
	}
	if p.histIdx < len(p.history)-1 {
		p.histIdx++
		p.SetValue(p.history[p.histIdx])
		return
	}
	p.histIdx = -1
	p.SetValue(p.draft)
}

// Autocomplete expands a partial command name using completer (Tab key).
func (p *Prompt) Autocomplete(completer func(prefix string) []string) {
	raw := p.input.Value()
	trimmed := strings.TrimLeft(raw, " ")
	if trimmed == "" || strings.Contains(trimmed, " ") {
		return
	}

	matches := completer(trimmed)
	if len(matches) == 0 {
		return
	}
	if len(matches) == 1 {
		p.SetValue(matches[0] + " ")
		return
	}

	// Complete longest common prefix when multiple commands match.
	lcp := longestCommonPrefix(matches)
	if len(lcp) > len(trimmed) {
		p.SetValue(lcp)
	}
}

// Update forwards Bubble Tea messages to the underlying textinput.
func (p *Prompt) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	p.input, cmd = p.input.Update(msg)
	return cmd
}

// View renders the textinput component.
func (p *Prompt) View() string {
	return p.input.View()
}

func longestCommonPrefix(items []string) string {
	if len(items) == 0 {
		return ""
	}
	prefix := items[0]
	for _, s := range items[1:] {
		for !strings.HasPrefix(s, prefix) {
			if len(prefix) == 0 {
				return ""
			}
			prefix = prefix[:len(prefix)-1]
		}
	}
	return prefix
}
