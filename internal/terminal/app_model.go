package terminal

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/mtntasci/AlafGadget/internal/advisories"
	"github.com/mtntasci/AlafGadget/internal/commands"
	"github.com/mtntasci/AlafGadget/internal/project"
	"github.com/mtntasci/AlafGadget/internal/scanner"
	"github.com/mtntasci/AlafGadget/internal/system"
)

// AppConfig holds startup configuration for the interactive AlafGadget TUI application.
type AppConfig struct {
	Version          string
	WorkDir          string
	Stdout           io.Writer
	Stderr           io.Writer
	NoColor          bool
	AdvisoriesClient *advisories.Client
	CollectSystem    func(ctx context.Context, workDir string) system.Snapshot
}

type initDataMsg struct {
	sys  system.Snapshot
	proj ProjectSummary
}

type cmdDoneMsg struct {
	rawLine string
	out     commands.OutputBlock
	err     error
}

// AppModel is the root Bubble Tea model for the standalone AlafGadget terminal app.
type AppModel struct {
	cfg      AppConfig
	theme    TUITheme
	registry *commands.Registry

	width  int
	height int

	sysSnap system.Snapshot
	projSum ProjectSummary
	showing string // "dashboard" | "history"

	prompt  Prompt
	output  OutputPane
	spinner spinner.Model

	running     bool
	runningText string
	cancelRun   context.CancelFunc
	statusMsg   string
	quitting    bool
}

// NewAppModel constructs an initialized AppModel ready for tea.NewProgram or unit tests.
func NewAppModel(cfg AppConfig) AppModel {
	if cfg.Version == "" {
		cfg.Version = "0.1.0"
	}
	if cfg.WorkDir == "" {
		cfg.WorkDir = "."
	}
	if cfg.CollectSystem == nil {
		cfg.CollectSystem = system.Collect
	}
	if cfg.AdvisoriesClient == nil {
		cfg.AdvisoriesClient = advisories.NewClient()
	}

	colorEnabled := !cfg.NoColor
	theme := NewTUITheme(cfg.Stdout, colorEnabled)
	reg := commands.DefaultRegistry()

	sp := spinner.New()
	sp.Spinner = spinner.Dot

	m := AppModel{
		cfg:       cfg,
		theme:     theme,
		registry:  reg,
		width:     110,
		height:    32,
		showing:   "dashboard",
		prompt:    NewPrompt(theme),
		output:    NewOutputPane(),
		spinner:   sp,
		statusMsg: "Ready · Type 'scan' to inspect project or 'help' for commands",
		projSum:   ProjectSummary{Directory: cfg.WorkDir},
	}
	m.output.SetSize(m.width-2, m.height-7)
	m.renderDashboardView()
	return m
}

// Init kicks off asynchronous telemetry/project discovery and spinner ticks.
func (m AppModel) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		loadInitialContextCmd(m.cfg),
	)
}

func loadInitialContextCmd(cfg AppConfig) tea.Cmd {
	return func() tea.Msg {
		sys := cfg.CollectSystem(context.Background(), cfg.WorkDir)
		projSum := ProjectSummary{Directory: cfg.WorkDir}
		if res, err := scanner.Scan(cfg.WorkDir, scanner.Options{}); err == nil {
			projSum.FileCount = len(res.Project.Files)
			projSum.Stacks = project.DetectStacks(res.Project.Files)
		}
		return initDataMsg{sys: sys, proj: projSum}
	}
}

// Update handles keyboard shortcuts, resize events, async command results, and spinner ticks.
func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.prompt.SetWidth(m.width)
		vpHeight := m.height - 6
		if vpHeight < 6 {
			vpHeight = 6
		}
		m.output.SetSize(m.width-2, vpHeight)
		if m.showing == "dashboard" {
			m.renderDashboardView()
		}
		return m, nil

	case initDataMsg:
		m.sysSnap = msg.sys
		m.projSum = msg.proj
		if m.showing == "dashboard" {
			m.renderDashboardView()
		}
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case cmdDoneMsg:
		m.running = false
		m.runningText = ""
		m.cancelRun = nil

		if msg.err != nil {
			header := m.theme.CmdHeader.Render("gadget > " + msg.rawLine)
			m.showing = "history"
			m.output.AppendBlock(header, m.theme.ErrorText.Render("error: "+msg.err.Error()))
			m.statusMsg = "Command failed"
			return m, nil
		}

		switch msg.out.Action {
		case commands.ActionExit:
			m.quitting = true
			return m, tea.Quit
		case commands.ActionClear:
			m.showing = "dashboard"
			m.renderDashboardView()
			m.statusMsg = msg.out.StatusText
			return m, nil
		default:
			header := m.theme.CmdHeader.Render("gadget > " + msg.rawLine)
			m.showing = "history"
			m.output.AppendBlock(header, msg.out.Body)
			if msg.out.StatusText != "" {
				m.statusMsg = msg.out.StatusText
			} else {
				m.statusMsg = "Ready"
			}
			return m, nil
		}

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC:
			if m.running && m.cancelRun != nil {
				m.cancelRun()
				m.statusMsg = "Canceling active command..."
				return m, nil
			}
			m.quitting = true
			return m, tea.Quit

		case tea.KeyCtrlD:
			if !m.running {
				m.quitting = true
				return m, tea.Quit
			}
			return m, nil

		case tea.KeyCtrlL:
			if !m.running {
				m.showing = "dashboard"
				m.renderDashboardView()
				m.statusMsg = "Dashboard restored"
			}
			return m, nil

		case tea.KeyUp:
			if !m.running {
				m.prompt.PrevHistory()
			}
			return m, nil

		case tea.KeyDown:
			if !m.running {
				m.prompt.NextHistory()
			}
			return m, nil

		case tea.KeyTab:
			if !m.running {
				m.prompt.Autocomplete(m.registry.Complete)
			}
			return m, nil

		case tea.KeyPgUp, tea.KeyPgDown, tea.KeyHome, tea.KeyEnd:
			return m, m.output.Update(msg)

		case tea.KeyEnter:
			if m.running {
				return m, nil
			}
			raw := m.prompt.Value()
			if raw == "" {
				return m, nil
			}
			m.prompt.AddHistory(raw)
			m.prompt.Reset()

			// Fast-path synchronous control commands for instant responsiveness.
			lower := strings.ToLower(raw)
			if lower == "exit" || lower == "quit" {
				m.quitting = true
				return m, tea.Quit
			}
			if lower == "clear" {
				m.showing = "dashboard"
				m.renderDashboardView()
				m.statusMsg = "Dashboard restored"
				return m, nil
			}

			ctx, cancel := context.WithCancel(context.Background())
			m.running = true
			m.cancelRun = cancel
			m.runningText = fmt.Sprintf("Running %q...", raw)
			m.statusMsg = m.runningText

			env := commands.Env{
				WorkDir:          m.cfg.WorkDir,
				Version:          m.cfg.Version,
				Width:            m.width,
				ColorEnabled:     m.theme.ColorEnabled,
				AdvisoriesClient: m.cfg.AdvisoriesClient,
				CollectSystem:    m.cfg.CollectSystem,
				Registry:         m.registry,
			}

			return m, runCommandAsync(ctx, m.registry, raw, env)
		}

		// Forward regular typing to the command prompt when idle.
		if !m.running {
			return m, m.prompt.Update(msg)
		}
		return m, nil

	case tea.MouseMsg:
		return m, m.output.Update(msg)
	}

	return m, nil
}

func runCommandAsync(ctx context.Context, reg *commands.Registry, raw string, env commands.Env) tea.Cmd {
	return func() tea.Msg {
		out, err := reg.Dispatch(ctx, raw, env)
		return cmdDoneMsg{rawLine: raw, out: out, err: err}
	}
}

func (m *AppModel) renderDashboardView() {
	dash := RenderDashboard(m.theme, m.cfg.Version, m.width-2, m.sysSnap, m.projSum, m.registry.All())
	m.output.SetContent(dash)
}

// View renders the full-screen terminal layout: scrollable viewport, command prompt, and status bar.
func (m AppModel) View() string {
	if m.quitting {
		return ""
	}

	var b strings.Builder
	b.WriteString(m.output.View())
	b.WriteString("\n")

	promptWidth := m.width - 4
	if promptWidth < 30 {
		promptWidth = 30
	}
	b.WriteString(m.theme.PromptBar.Width(promptWidth).Render(m.prompt.View()))
	b.WriteString("\n")

	var status string
	if m.running {
		status = fmt.Sprintf(" %s %s  ·  Ctrl+C cancel", m.spinner.View(), m.runningText)
	} else {
		status = fmt.Sprintf(" %s  ·  ↑/↓ history · Tab complete · PgUp/PgDn scroll · Ctrl+L clear · Ctrl+C exit", m.statusMsg)
	}
	b.WriteString(m.theme.StatusBar.Render(status))

	return b.String()
}
