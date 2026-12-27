// Package commands implements the UI-independent command registry, argument tokenizer,
// and interactive command handlers for the AlafGadget terminal application.
package commands

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/mtntasci/AlafGadget/internal/advisories"
	"github.com/mtntasci/AlafGadget/internal/report"
	"github.com/mtntasci/AlafGadget/internal/system"
)

// Action communicates a control signal from a command back to the host TUI loop.
type Action int

const (
	ActionNone Action = iota
	ActionClear
	ActionExit
)

// OutputBlock represents the rendered result of executing an interactive command.
// When Sections contains multiple panels, the TUI can reveal them progressively.
type OutputBlock struct {
	Title       string
	Body        string
	Sections    []string
	HasCritical bool
	Report      *report.Report
	Action      Action
	StatusText  string
}

// Env provides runtime context and injectable dependencies for command execution.
type Env struct {
	WorkDir          string
	Version          string
	Width            int
	ColorEnabled     bool
	AdvisoriesClient *advisories.Client
	CollectSystem    func(ctx context.Context, workDir string) system.Snapshot
	Registry         *Registry
	LastReport       *report.Report
}

// Command is implemented by every interactive AlafGadget command.
type Command interface {
	Name() string
	Description() string
	Usage() string
	Run(ctx context.Context, args []string, env Env) (OutputBlock, error)
}

// Registry stores registered interactive commands in registration order.
type Registry struct {
	order []string
	byKey map[string]Command
}

// NewRegistry creates an empty command Registry.
func NewRegistry() *Registry {
	return &Registry{
		byKey: make(map[string]Command),
	}
}

// DefaultRegistry returns a Registry pre-populated with all built-in AlafGadget commands.
func DefaultRegistry() *Registry {
	r := NewRegistry()
	r.Register(
		NewScanCommand(),
		NewExportCommand(),
		NewInfoCommand(),
		NewAdvisoriesCommand(),
		NewHelpCommand(),
		NewClearCommand(),
		NewExitCommand(),
	)
	return r
}

// Register adds one or more commands to the registry.
func (r *Registry) Register(cmds ...Command) {
	for _, c := range cmds {
		if c == nil || c.Name() == "" {
			continue
		}
		key := strings.ToLower(c.Name())
		if _, exists := r.byKey[key]; !exists {
			r.order = append(r.order, key)
		}
		r.byKey[key] = c
	}
}

// Get looks up a command by name (case-insensitive).
func (r *Registry) Get(name string) (Command, bool) {
	c, ok := r.byKey[strings.ToLower(strings.TrimSpace(name))]
	return c, ok
}

// All returns all registered commands in registration order.
func (r *Registry) All() []Command {
	out := make([]Command, 0, len(r.order))
	for _, k := range r.order {
		out = append(out, r.byKey[k])
	}
	return out
}

// Names returns all registered command names in registration order.
func (r *Registry) Names() []string {
	return slices.Clone(r.order)
}

// Complete returns command names matching prefix (case-insensitive).
func (r *Registry) Complete(prefix string) []string {
	p := strings.ToLower(strings.TrimSpace(prefix))
	var matches []string
	for _, name := range r.order {
		if strings.HasPrefix(name, p) {
			matches = append(matches, name)
		}
	}
	return matches
}

// Dispatch tokenizes rawLine, locates the matching command, and executes it.
func (r *Registry) Dispatch(ctx context.Context, rawLine string, env Env) (OutputBlock, error) {
	tokens, err := ParseCommandLine(rawLine)
	if err != nil {
		return OutputBlock{}, err
	}
	if len(tokens) == 0 {
		return OutputBlock{}, nil
	}

	cmdName := strings.ToLower(tokens[0])
	cmd, ok := r.Get(cmdName)
	if !ok {
		return OutputBlock{}, fmt.Errorf("unknown command %q — type 'help' to see available commands", tokens[0])
	}

	if env.Registry == nil {
		env.Registry = r
	}
	return cmd.Run(ctx, tokens[1:], env)
}

// ParseCommandLine splits a command line into tokens while respecting single and double quotes.
func ParseCommandLine(line string) ([]string, error) {
	var (
		tokens  []string
		current strings.Builder
		inToken bool
		quote   rune
		escaped bool
	)

	for _, r := range line {
		if escaped {
			current.WriteRune(r)
			escaped = false
			inToken = true
			continue
		}

		if r == '\\' && quote != '\'' {
			escaped = true
			inToken = true
			continue
		}

		if quote != 0 {
			if r == quote {
				quote = 0
			} else {
				current.WriteRune(r)
			}
			continue
		}

		switch r {
		case '"', '\'':
			quote = r
			inToken = true
		case ' ', '\t', '\r', '\n':
			if inToken {
				tokens = append(tokens, current.String())
				current.Reset()
				inToken = false
			}
		default:
			current.WriteRune(r)
			inToken = true
		}
	}

	if escaped {
		current.WriteRune('\\')
	}
	if quote != 0 {
		return nil, fmt.Errorf("unterminated quote %c in command", quote)
	}
	if inToken {
		tokens = append(tokens, current.String())
	}
	return tokens, nil
}

// FormatCount formats non-negative integers with comma thousand separators (e.g. 1284 -> "1,284").
func FormatCount(n int) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var b strings.Builder
	rem := len(s) % 3
	if rem > 0 {
		b.WriteString(s[:rem])
		if len(s) > rem {
			b.WriteByte(',')
		}
	}
	for i := rem; i < len(s); i += 3 {
		if i > rem {
			b.WriteByte(',')
		}
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

// RenderBar renders a compact ASCII/Unicode progress bar for percentage values (0..100).
func RenderBar(pct float64, width int) string {
	if width <= 0 {
		width = 16
	}
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	filled := int((pct / 100.0) * float64(width))
	if filled > width {
		filled = width
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}
