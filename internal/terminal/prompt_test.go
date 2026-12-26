package terminal

import (
	"io"
	"strings"
	"testing"
)

func TestPromptHistoryAndTabAutocomplete(t *testing.T) {
	theme := NewTUITheme(io.Discard, false)
	p := NewPrompt(theme)

	p.AddHistory("info")
	p.AddHistory("scan .")
	p.AddHistory("scan .") // consecutive duplicate ignored

	p.SetValue("draft")
	p.PrevHistory()
	if got := p.Value(); got != "scan ." {
		t.Fatalf("first PrevHistory = %q, want 'scan .'", got)
	}
	p.PrevHistory()
	if got := p.Value(); got != "info" {
		t.Fatalf("second PrevHistory = %q, want 'info'", got)
	}
	p.NextHistory()
	if got := p.Value(); got != "scan ." {
		t.Fatalf("NextHistory = %q, want 'scan .'", got)
	}
	p.NextHistory()
	if got := p.Value(); got != "draft" {
		t.Fatalf("NextHistory back to draft = %q, want 'draft'", got)
	}

	completer := func(prefix string) []string {
		all := []string{"scan", "info", "advisories", "help", "clear", "exit"}
		var out []string
		for _, c := range all {
			if strings.HasPrefix(c, prefix) {
				out = append(out, c)
			}
		}
		return out
	}

	p.SetValue("sc")
	p.Autocomplete(completer)
	if got := p.input.Value(); got != "scan " {
		t.Errorf("Autocomplete('sc') = %q, want 'scan '", got)
	}

	p.SetValue("adv")
	p.Autocomplete(completer)
	if got := p.input.Value(); got != "advisories " {
		t.Errorf("Autocomplete('adv') = %q, want 'advisories '", got)
	}
}
