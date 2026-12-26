package terminal

import (
	"context"
	"io"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/mtntasci/AlafGadget/internal/advisories"
	"github.com/mtntasci/AlafGadget/internal/commands"
	"github.com/mtntasci/AlafGadget/internal/system"
)

func TestDashboardRendersAcrossWidths(t *testing.T) {
	theme := NewTUITheme(io.Discard, false)
	sys := system.Snapshot{
		OSDisplay:     "Ubuntu 22.04",
		OSUpdateHint:  "24.04 available",
		Arch:          "amd64",
		CPUPercent:    18.5,
		CPUAvailable:  true,
		MemUsedGB:     5.2,
		MemTotalGB:    16.0,
		MemPercent:    32.5,
		MemAvailable:  true,
		DiskPercent:   42.0,
		DiskAvailable: true,
		CPUTempC:      54.0,
		TempAvailable: true,
	}
	proj := ProjectSummary{
		Directory: "AlafGadget",
		Stacks:    []string{"go", "docker"},
		FileCount: 1284,
	}
	cmds := commands.DefaultRegistry().All()

	for _, w := range []int{80, 120, 160} {
		out := RenderDashboard(theme, "0.1.0", w, sys, proj, cmds)
		for _, want := range []string{"SYSTEM", "PROJECT", "COMMANDS", "Ubuntu 22.04", "1,284"} {
			if !strings.Contains(out, want) {
				t.Errorf("width %d dashboard missing %q", w, want)
			}
		}
	}
}

func TestAppModelKeyTransitions(t *testing.T) {
	cfg := AppConfig{
		Version: "0.1.0",
		WorkDir: t.TempDir(),
		Stdout:  io.Discard,
		NoColor: true,
		AdvisoriesClient: &advisories.Client{
			Endpoint: "http://127.0.0.1:1",
		},
		CollectSystem: func(_ context.Context, _ string) system.Snapshot {
			return system.Snapshot{
				OSDisplay:    "Linux",
				Arch:         "amd64",
				CPUPercent:   10,
				CPUAvailable: true,
				MemUsedGB:    2,
				MemTotalGB:   8,
				MemAvailable: true,
			}
		},
	}

	m := NewAppModel(cfg)

	// Resize event.
	next, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	m = next.(AppModel)

	// Type "info" + Enter and execute returned async command.
	for _, r := range "info" {
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = next.(AppModel)
	}
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(AppModel)
	if !m.running || cmd == nil {
		t.Fatalf("expected async command to start on 'info' + Enter")
	}

	msg := cmd()
	next, _ = m.Update(msg)
	m = next.(AppModel)
	if m.running {
		t.Fatalf("expected running=false after cmdDoneMsg")
	}
	if !strings.Contains(m.View(), "System Telemetry") {
		t.Errorf("expected System Telemetry in View after 'info', got:\n%s", m.View())
	}

	// Type "help" + Enter.
	for _, r := range "help" {
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = next.(AppModel)
	}
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(AppModel)
	next, _ = m.Update(cmd())
	m = next.(AppModel)
	if !strings.Contains(m.View(), "Available Commands") {
		t.Errorf("expected Available Commands in View after 'help'")
	}

	// Type "exit" + Enter -> quitting=true + tea.Quit.
	for _, r := range "exit" {
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = next.(AppModel)
	}
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(AppModel)
	if !m.quitting || cmd == nil {
		t.Fatalf("expected quitting=true and tea.Quit on 'exit'")
	}
}

func TestAppModelProgressiveRevealAndCriticalBlink(t *testing.T) {
	m := NewAppModel(AppConfig{
		Version: "0.1.0",
		WorkDir: t.TempDir(),
		Stdout:  io.Discard,
		NoColor: true,
	})

	// Deliver a multi-section critical scan result.
	next, cmd := m.Update(cmdDoneMsg{
		rawLine: "scan",
		out: commands.OutputBlock{
			Title:       "Scan Report",
			Body:        "PANEL1\n\nPANEL2\n\nPANEL3",
			Sections:    []string{"PANEL1", "PANEL2", "PANEL3"},
			HasCritical: true,
			StatusText:  "Scan complete",
		},
	})
	m = next.(AppModel)

	if cmd == nil {
		t.Fatalf("expected tick commands for progressive reveal and critical blink")
	}
	if !m.hasCritical || !m.blinkOn {
		t.Fatalf("expected hasCritical=true and blinkOn=true")
	}
	if !strings.Contains(m.View(), "! CRITICAL") {
		t.Errorf("expected blinking '! CRITICAL' indicator in View")
	}
	if len(m.pendingSections) != 2 {
		t.Fatalf("expected 2 pending sections after showing 1/3, got %d", len(m.pendingSections))
	}

	// Toggle blink tick.
	next, _ = m.Update(blinkTickMsg{})
	m = next.(AppModel)
	if m.blinkOn {
		t.Errorf("expected blinkOn to toggle to false on blinkTickMsg")
	}

	// Reveal remaining sections one by one.
	next, _ = m.Update(revealNextSectionMsg{})
	m = next.(AppModel)
	if len(m.pendingSections) != 1 || !strings.Contains(m.output.content, "PANEL2") {
		t.Errorf("expected PANEL2 revealed with 1 section remaining")
	}

	next, _ = m.Update(revealNextSectionMsg{})
	m = next.(AppModel)
	if len(m.pendingSections) != 0 || !strings.Contains(m.output.content, "PANEL3") {
		t.Errorf("expected PANEL3 revealed with 0 sections remaining")
	}
}
