package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var bannerLines = []string{
	"   ▄▀█ █░░ ▄▀█ █▀▀ █▀▀ ▄▀█ █▀▄ █▀▀ █▀▀ ▀█▀",
	"   █▀█ █▄▄ █▀█ █▀░ █▄█ █▀█ █▄▀ █▄█ ██▄ ░█░",
}

// RGB endpoints for the Crimson Red (#FF3B5C) -> Electric Purple (#8B5CF6) gradient.
const (
	gradStartR, gradStartG, gradStartB = 0xFF, 0x3B, 0x5C
	gradEndR, gradEndG, gradEndB       = 0x8B, 0x5C, 0xF6
)

// RenderBanner renders the ALAFGADGET block logo with an optional TrueColor horizontal gradient
// and version tagline. When theme.ColorEnabled is false, zero ANSI codes are emitted.
func RenderBanner(theme Theme, version string) string {
	tagline := fmt.Sprintf("   v%s · local deterministic code inspector", version)
	if !theme.ColorEnabled {
		return bannerLines[0] + "\n" + bannerLines[1] + tagline
	}

	rendered := make([]string, len(bannerLines))
	for i, line := range bannerLines {
		rendered[i] = renderGradientLine(theme.Renderer, line)
	}
	rendered[1] += theme.Muted.Render(tagline)
	return strings.Join(rendered, "\n")
}

func renderGradientLine(r *lipgloss.Renderer, line string) string {
	runes := []rune(line)
	total := len(runes)
	if total == 0 {
		return ""
	}

	var b strings.Builder
	for i, ch := range runes {
		if ch == ' ' {
			b.WriteRune(' ')
			continue
		}
		t := float64(i) / float64(max(total-1, 1))
		cr := int(float64(gradStartR) + t*float64(gradEndR-gradStartR))
		cg := int(float64(gradStartG) + t*float64(gradEndG-gradStartG))
		cb := int(float64(gradStartB) + t*float64(gradEndB-gradStartB))
		hex := fmt.Sprintf("#%02X%02X%02X", cr, cg, cb)
		b.WriteString(r.NewStyle().Foreground(lipgloss.Color(hex)).Render(string(ch)))
	}
	return b.String()
}
