package commands

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/mtntasci/AlafGadget/internal/advisories"
	"github.com/mtntasci/AlafGadget/internal/ui"
)

// AdvisoriesCommand fetches and displays recent critical/high public security advisories.
type AdvisoriesCommand struct{}

// NewAdvisoriesCommand creates an AdvisoriesCommand.
func NewAdvisoriesCommand() *AdvisoriesCommand { return &AdvisoriesCommand{} }

func (c *AdvisoriesCommand) Name() string { return "advisories" }
func (c *AdvisoriesCommand) Description() string {
	return "Show critical/high public advisories (last 10 days)"
}
func (c *AdvisoriesCommand) Usage() string { return "advisories" }

func (c *AdvisoriesCommand) Run(ctx context.Context, _ []string, env Env) (OutputBlock, error) {
	client := env.AdvisoriesClient
	if client == nil {
		client = advisories.NewClient()
	}

	theme := ui.NewTheme(io.Discard, env.ColorEnabled)
	res := client.FetchRecent(ctx, nil, 8)

	box := theme.ContextBox
	if env.Width > 20 && env.Width < 78 {
		box = box.Width(env.Width - 4)
	}

	if res.Offline {
		msg := strings.Join([]string{
			theme.UnknownBadge.Render("Security Advisories (Offline)"),
			"Public advisory feed is unreachable or timed out.",
			"AlafGadget local security scans continue working 100% offline.",
		}, "\n")
		return OutputBlock{
			Title:      "Security Advisories",
			Body:       box.Render(msg),
			StatusText: "Advisories unavailable (offline)",
		}, nil
	}

	if len(res.Items) == 0 {
		msg := strings.Join([]string{
			theme.Accent.Render("Recent Critical Advisories (Last 10 Days)"),
			"No matching critical/high advisories in the last 10 days.",
		}, "\n")
		return OutputBlock{
			Title:      "Security Advisories",
			Body:       box.Render(msg),
			StatusText: "0 recent advisories",
		}, nil
	}

	lines := []string{theme.Accent.Render(fmt.Sprintf("Recent Critical Advisories (Last 10 Days · %d)", len(res.Items)))}
	for _, adv := range res.Items {
		sevStyle := theme.HighBadge
		if adv.Severity == "critical" {
			sevStyle = theme.CriticalBadge
		}
		id := adv.GHSAID
		if adv.CVEID != "" {
			id = adv.CVEID
		}
		pkg := adv.Package
		if adv.Ecosystem != "" && pkg != "" {
			pkg = fmt.Sprintf("%s (%s)", pkg, adv.Ecosystem)
		}
		summary := adv.Summary
		if len(summary) > 68 {
			summary = summary[:65] + "..."
		}
		lines = append(lines, fmt.Sprintf("%s  %s  %s",
			sevStyle.Render(strings.ToUpper(adv.Severity)),
			theme.Bold.Render(id),
			theme.Muted.Render(pkg),
		))
		lines = append(lines, "   "+summary)
	}

	return OutputBlock{
		Title:      "Security Advisories",
		Body:       box.Render(strings.Join(lines, "\n")),
		StatusText: fmt.Sprintf("Loaded %d advisories", len(res.Items)),
	}, nil
}
