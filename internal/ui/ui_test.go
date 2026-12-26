package ui

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestBannerNoColorEmitsZeroANSI(t *testing.T) {
	var buf bytes.Buffer
	theme := NewTheme(&buf, false)

	banner := RenderBanner(theme, "0.1.0")
	if strings.Contains(banner, "\x1b[") {
		t.Fatalf("expected no ANSI escape sequences when ColorEnabled=false, got %q", banner)
	}
	if !strings.Contains(banner, "▄▀█") {
		t.Errorf("expected ALAFGADGET block logo in banner, got %q", banner)
	}
}

func TestBannerWithColorEmitsTrueColorANSI(t *testing.T) {
	var buf bytes.Buffer
	theme := NewTheme(&buf, true)

	banner := RenderBanner(theme, "0.1.0")
	if !strings.Contains(banner, "\x1b[") {
		t.Fatalf("expected ANSI escape sequences when ColorEnabled=true")
	}
	if !strings.Contains(banner, "▄") {
		t.Errorf("expected ALAFGADGET block logo in colored banner")
	}
}

func TestShouldUseColorRespectsNoColorAndNonTTY(t *testing.T) {
	var buf bytes.Buffer
	if ShouldUseColor(&buf, false) {
		t.Errorf("non-TTY bytes.Buffer should disable color")
	}
	if ShouldUseColor(&buf, true) {
		t.Errorf("--no-color should disable color")
	}

	t.Setenv("NO_COLOR", "1")
	if ShouldUseColor(&buf, false) {
		t.Errorf("NO_COLOR env var should disable color")
	}
}

func TestSpinnerDisabledAndEnabledLifecycle(t *testing.T) {
	var disabledBuf bytes.Buffer
	sDisabled := NewSpinner(&disabledBuf, "Scanning...", false)
	sDisabled.Start()
	sDisabled.Stop()
	if disabledBuf.Len() != 0 {
		t.Errorf("disabled spinner should write nothing, got %q", disabledBuf.String())
	}

	var enabledBuf bytes.Buffer
	sEnabled := NewSpinner(&enabledBuf, "Scanning...", true)
	sEnabled.Start()
	time.Sleep(100 * time.Millisecond)
	sEnabled.Stop()
	// Calling Stop twice must be safe.
	sEnabled.Stop()

	out := enabledBuf.String()
	if !strings.Contains(out, "Scanning...") || !strings.HasSuffix(out, "\r") || strings.Contains(out, "\x1b[K") {
		t.Errorf("expected spinner frame and clean space-overwrite suffix, got %q", out)
	}
}
