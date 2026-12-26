package report

import (
	"fmt"
	"io"
	"strings"

	"github.com/mtntasci/AlafGadget/internal/model"
	"github.com/mtntasci/AlafGadget/internal/ui"
)

// WriteText renders rep as a Lipgloss-styled terminal report using theme.
// When theme.ColorEnabled is false, no ANSI escape sequences are emitted.
func WriteText(w io.Writer, rep Report, theme ui.Theme, exitCode int) error {
	var b strings.Builder

	// 1. Opening logo banner.
	b.WriteString("\n")
	b.WriteString(ui.RenderBanner(theme, rep.Version))
	b.WriteString("\n\n")

	// 2. Scan Context box.
	target := rep.Target
	if target == "" {
		target = rep.Project
	}
	stacks := formatStacks(rep.TechStacks)

	label := func(name string, width int) string {
		return theme.Muted.Render(fmt.Sprintf("%-*s", width, name))
	}

	var ctxLines []string
	ctxLines = append(ctxLines, theme.Accent.Render("Scan Context"))
	ctxLines = append(ctxLines, fmt.Sprintf("%s %s", label("Target", 10), target))
	ctxLines = append(ctxLines, fmt.Sprintf("%s %s", label("Stacks", 10), stacks))
	ctxLines = append(ctxLines, fmt.Sprintf("%s %d files  ·  %d checks executed  ·  %dms",
		label("Scanned", 10),
		rep.Summary.FilesScanned,
		rep.Summary.ChecksExecuted,
		rep.DurationMS,
	))
	if rep.MinSeverity != model.SeverityInfo || rep.Summary.FilteredOut > 0 {
		ctxLines = append(ctxLines, fmt.Sprintf("%s >= %s (%d filtered out)",
			label("Filter", 10),
			strings.ToUpper(string(rep.MinSeverity)),
			rep.Summary.FilteredOut,
		))
	}
	b.WriteString(theme.ContextBox.Render(strings.Join(ctxLines, "\n")))
	b.WriteString("\n\n")

	// 3. Severity summary strip.
	sep := theme.Muted.Render("  │  ")
	summaryStrip := fmt.Sprintf("  %s %d%s%s %d%s%s %d%s%s %d%s%s %d%s%s %d",
		theme.CriticalBadge.Render("CRITICAL"), rep.Summary.Critical, sep,
		theme.HighBadge.Render("HIGH"), rep.Summary.High, sep,
		theme.MediumBadge.Render("MEDIUM"), rep.Summary.Medium, sep,
		theme.LowBadge.Render("LOW"), rep.Summary.Low, sep,
		theme.InfoBadge.Render("INFO"), rep.Summary.Info, sep,
		theme.UnknownBadge.Render("UNKNOWN"), rep.Summary.ChecksUnknown,
	)
	b.WriteString(summaryStrip)
	b.WriteString("\n\n")

	// 4. Tree-structured finding cards.
	if len(rep.Findings) == 0 {
		b.WriteString("  ")
		b.WriteString(theme.PassBadge.Render("PASS"))
		b.WriteString("  No findings matching the active severity filter.\n\n")
	} else {
		for _, f := range rep.Findings {
			sevLabel := strings.ToUpper(string(f.Severity))
			b.WriteString(fmt.Sprintf("  %s  %s  %s · %s\n",
				theme.FailBadge.Render("FAIL"),
				theme.SeverityStyle(f.Severity).Render(sevLabel),
				theme.Bold.Render(f.RuleID),
				f.Title,
			))
			b.WriteString(fmt.Sprintf("  %s %s %s:%d:%d\n",
				theme.TreeBranch.Render("├─"),
				label("File", 9),
				f.File, f.Line, f.Column,
			))
			if f.Evidence != "" {
				b.WriteString(fmt.Sprintf("  %s %s %s\n",
					theme.TreeBranch.Render("├─"),
					label("Evidence", 9),
					f.Evidence,
				))
			}
			b.WriteString(fmt.Sprintf("  %s %s %s\n\n",
				theme.TreeBranch.Render("╰─"),
				label("Detail", 9),
				f.Description,
			))
		}
	}

	// 5. Scan Errors / Unknown warning box (if any).
	if len(rep.Errors) > 0 {
		var errLines []string
		errLines = append(errLines, theme.UnknownBadge.Render(fmt.Sprintf("Scan Errors / Unknown (%d)", len(rep.Errors))))
		for _, e := range rep.Errors {
			loc := e.Phase
			if e.CheckID != "" {
				loc = e.CheckID
			}
			if e.File != "" {
				errLines = append(errLines, fmt.Sprintf("• [%s] %s: %s", loc, e.File, e.Message))
			} else {
				errLines = append(errLines, fmt.Sprintf("• [%s] %s", loc, e.Message))
			}
		}
		b.WriteString(theme.WarnBox.Render(strings.Join(errLines, "\n")))
		b.WriteString("\n\n")
	}

	// 6. Verdict box.
	if exitCode == 1 {
		blocking := rep.Summary.Critical + rep.Summary.High
		title := theme.FailBadge.Render("Verdict: BLOCKED (Exit 1)")
		msg := fmt.Sprintf("%d critical/high finding(s) require attention before commit or deploy.", blocking)
		if blocking == 0 {
			msg = "Critical or high-severity findings were detected (filtered from display by --severity)."
		}
		b.WriteString(theme.BlockBox.Render(title + "\n" + msg))
	} else {
		title := theme.PassBadge.Render("Verdict: PASSED (Exit 0)")
		msg := "No critical or high-severity findings detected."
		if rep.Summary.ErrorCount > 0 {
			msg = "No critical or high-severity findings detected, but some files could not be inspected (see Scan Errors above)."
		}
		b.WriteString(theme.PassBox.Render(title + "\n" + msg))
	}
	b.WriteString("\n")

	_, err := io.WriteString(w, b.String())
	return err
}

func formatStacks(stacks []string) string {
	if len(stacks) == 0 {
		return "Generic"
	}
	pretty := make([]string, len(stacks))
	for i, s := range stacks {
		switch s {
		case "go":
			pretty[i] = "Go"
		case "nodejs":
			pretty[i] = "Node.js"
		case "python":
			pretty[i] = "Python"
		case "rust":
			pretty[i] = "Rust"
		case "php":
			pretty[i] = "PHP"
		case "ruby":
			pretty[i] = "Ruby"
		case "docker":
			pretty[i] = "Docker"
		case "docker-compose":
			pretty[i] = "Docker Compose"
		default:
			pretty[i] = s
		}
	}
	return strings.Join(pretty, " · ")
}
