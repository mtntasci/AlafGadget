package terminal

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/mtntasci/AlafGadget/internal/advisories"
	"github.com/mtntasci/AlafGadget/internal/commands"
	"github.com/mtntasci/AlafGadget/internal/project"
	"github.com/mtntasci/AlafGadget/internal/report"
	"github.com/mtntasci/AlafGadget/internal/scanner"
	"github.com/mtntasci/AlafGadget/internal/system"
)

const (
	// DefaultRevealInterval is the pause between progressively revealed report sections.
	DefaultRevealInterval = 2 * time.Second

	// criticalBlinkInterval controls the blink cadence of the red critical exclamation alert.
	criticalBlinkInterval = 450 * time.Millisecond
)

// AppConfig holds startup configuration for the interactive AlafGadget TUI application.
type AppConfig struct {
	Version          string
	WorkDir          string
	Stdout           io.Writer
	Stderr           io.Writer
	NoColor          bool
	RevealInterval   time.Duration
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

type revealNextSectionMsg struct{}

type blinkTickMsg struct{}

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

	// Progressive staged reveal state (2s interval between sections).
	revealInterval  time.Duration
	pendingSections []string
	totalSections   int
	finalStatusText string

	// Blinking red exclamation state when a CRITICAL finding is detected.
	hasCritical bool
	blinkOn     bool

	// Cached report from the latest scan for the `export` command.
	lastReport *report.Report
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

	revealInterval := cfg.RevealInterval
	if revealInterval == 0 {
		revealInterval = DefaultRevealInterval
	} else if revealInterval < 0 {
		revealInterval = 0
	}

	colorEnabled := !cfg.NoColor
	theme := NewTUITheme(cfg.Stdout, colorEnabled)
	reg := commands.DefaultRegistry()

	sp := spinner.New()
	sp.Spinner = spinner.Dot

	m := AppModel{
		cfg:            cfg,
		theme:          theme,
		registry:       reg,
		width:          110,
		height:         32,
		showing:        "dashboard",
		prompt:         NewPrompt(theme),
		output:         NewOutputPane(),
		spinner:        sp,
		statusMsg:      "Ready · Type 'scan' to inspect project or 'help' for commands",
		projSum:        ProjectSummary{Directory: cfg.WorkDir},
		revealInterval: revealInterval,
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

func scheduleRevealTick(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg {
		return revealNextSectionMsg{}
	})
}

func scheduleBlinkTick() tea.Cmd {
	return tea.Tick(criticalBlinkInterval, func(time.Time) tea.Msg {
		return blinkTickMsg{}
	})
}

// Update handles keyboard shortcuts, resize events, async command results, staged reveals, and critical blink ticks.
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

	case blinkTickMsg:
		if !m.hasCritical {
			m.blinkOn = false
			return m, nil
		}
		m.blinkOn = !m.blinkOn
		return m, scheduleBlinkTick()

	case revealNextSectionMsg:
		if len(m.pendingSections) == 0 {
			return m, nil
		}
		nextSec := m.pendingSections[0]
		m.pendingSections = m.pendingSections[1:]
		m.output.AppendBlock("", nextSec)

		if len(m.pendingSections) > 0 {
			shown := m.totalSections - len(m.pendingSections)
			m.statusMsg = fmt.Sprintf("Showing section %d/%d...", shown, m.totalSections)
			return m, scheduleRevealTick(m.revealInterval)
		}

		if m.finalStatusText != "" {
			m.statusMsg = m.finalStatusText
		} else {
			m.statusMsg = "Ready"
		}
		return m, nil

	case cmdDoneMsg:
		m.running = false
		m.runningText = ""
		m.cancelRun = nil
		m.pendingSections = nil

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
			m.hasCritical = false
			m.blinkOn = false
			m.renderDashboardView()
			m.statusMsg = msg.out.StatusText
			return m, nil
		default:
			var cmds []tea.Cmd

			if msg.out.Report != nil {
				m.lastReport = msg.out.Report
			}

			// Trigger blinking red exclamation indicator when a CRITICAL finding is present.
			if msg.out.HasCritical {
				if !m.hasCritical {
					m.hasCritical = true
					m.blinkOn = true
					cmds = append(cmds, scheduleBlinkTick())
				}
			} else if strings.HasPrefix(strings.ToLower(strings.TrimSpace(msg.rawLine)), "scan") {
				m.hasCritical = false
				m.blinkOn = false
			}

			header := m.theme.CmdHeader.Render("gadget > " + msg.rawLine)
			m.showing = "history"

			// Reveal multi-section reports progressively with a 2-second interval between panels.
			if len(msg.out.Sections) > 1 && m.revealInterval > 0 {
				m.output.AppendBlock(header, msg.out.Sections[0])
				m.pendingSections = append([]string(nil), msg.out.Sections[1:]...)
				m.totalSections = len(msg.out.Sections)
				m.finalStatusText = msg.out.StatusText
				m.statusMsg = fmt.Sprintf("Showing section 1/%d...", m.totalSections)
				cmds = append(cmds, scheduleRevealTick(m.revealInterval))
			} else {
				m.output.AppendBlock(header, msg.out.Body)
				if msg.out.StatusText != "" {
					m.statusMsg = msg.out.StatusText
				} else {
					m.statusMsg = "Ready"
				}
			}

			return m, tea.Batch(cmds...)
		}

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC:
			if m.running && m.cancelRun != nil {
				m.cancelRun()
				m.statusMsg = "Canceling active command..."
				return m, nil
			}
			if len(m.pendingSections) > 0 {
				m.pendingSections = nil
				m.statusMsg = "Section reveal canceled"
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
				m.pendingSections = nil
				m.hasCritical = false
				m.blinkOn = false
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
			m.pendingSections = nil

			// Fast-path synchronous control commands for instant responsiveness.
			lower := strings.ToLower(raw)
			if lower == "exit" || lower == "quit" {
				m.quitting = true
				return m, tea.Quit
			}
			if lower == "clear" {
				m.hasCritical = false
				m.blinkOn = false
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
				LastReport:       m.lastReport,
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

	var critPrefix string
	if m.hasCritical {
		if m.blinkOn {
			critPrefix = m.theme.CriticalAlert.Render(" ! CRITICAL ") + " "
		} else {
			critPrefix = m.theme.CriticalAlertDim.Render("   CRITICAL ") + " "
		}
	}

	var status string
	if m.running {
		status = fmt.Sprintf(" %s %s  ·  Ctrl+C cancel", m.spinner.View(), m.runningText)
	} else if len(m.pendingSections) > 0 {
		status = fmt.Sprintf(" %s%s %s  ·  Ctrl+C skip wait", critPrefix, m.spinner.View(), m.statusMsg)
	} else {
		status = fmt.Sprintf(" %s%s  ·  ↑/↓ history · Tab complete · PgUp/PgDn scroll · Ctrl+L clear · Ctrl+C exit", critPrefix, m.statusMsg)
	}
	b.WriteString(m.theme.StatusBar.Render(status))

	return b.String()
}
