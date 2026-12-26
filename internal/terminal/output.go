package terminal

import (
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
)

// OutputPane manages the scrollable viewport for dashboard and command outputs.
type OutputPane struct {
	vp      viewport.Model
	ready   bool
	content string
}

// NewOutputPane creates an OutputPane with sensible default dimensions.
func NewOutputPane() OutputPane {
	vp := viewport.New(80, 20)
	vp.MouseWheelEnabled = true
	return OutputPane{vp: vp}
}

// SetSize updates the viewport width and height.
func (o *OutputPane) SetSize(width, height int) {
	if width < 20 {
		width = 20
	}
	if height < 5 {
		height = 5
	}
	o.vp.Width = width
	o.vp.Height = height
	o.ready = true
	o.vp.SetContent(o.content)
}

// SetContent replaces the viewport content and resets scroll to the top.
func (o *OutputPane) SetContent(s string) {
	o.content = s
	o.vp.SetContent(o.content)
	o.vp.GotoTop()
}

// AppendBlock appends a command echo and rendered block to the output history
// and scrolls smoothly to the bottom.
func (o *OutputPane) AppendBlock(header, body string) {
	var b strings.Builder
	if o.content != "" {
		b.WriteString(o.content)
		b.WriteString("\n\n")
	}
	if header != "" {
		b.WriteString(header)
		b.WriteString("\n")
	}
	b.WriteString(body)
	o.content = b.String()
	o.vp.SetContent(o.content)
	o.vp.GotoBottom()
}

// Update forwards navigation/mouse events to the underlying viewport.
func (o *OutputPane) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	o.vp, cmd = o.vp.Update(msg)
	return cmd
}

// View renders the scrollable viewport.
func (o *OutputPane) View() string {
	return o.vp.View()
}

// ScrollPercent returns the current vertical scroll percentage (0..1).
func (o *OutputPane) ScrollPercent() float64 {
	return o.vp.ScrollPercent()
}
