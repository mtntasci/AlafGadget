package commands

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/mtntasci/AlafGadget/internal/advisories"
	"github.com/mtntasci/AlafGadget/internal/system"
)

func TestParseCommandLineWithQuotes(t *testing.T) {
	tokens, err := ParseCommandLine(`scan "./my app" --severity high --exclude 'a b'`)
	if err != nil {
		t.Fatalf("ParseCommandLine failed: %v", err)
	}
	want := []string{"scan", "./my app", "--severity", "high", "--exclude", "a b"}
	if !slices.Equal(tokens, want) {
		t.Errorf("tokens = %v, want %v", tokens, want)
	}

	if _, err := ParseCommandLine(`scan "unterminated`); err == nil {
		t.Errorf("expected error for unterminated quote")
	}
}

func TestRegistryDispatchAndBuiltInCommands(t *testing.T) {
	reg := DefaultRegistry()

	if matches := reg.Complete("sc"); !slices.Equal(matches, []string{"scan"}) {
		t.Errorf("Complete(sc) = %v, want [scan]", matches)
	}
	if matches := reg.Complete("adv"); !slices.Equal(matches, []string{"advisories"}) {
		t.Errorf("Complete(adv) = %v, want [advisories]", matches)
	}

	env := Env{
		WorkDir:      ".",
		Version:      "0.1.0",
		Width:        80,
		ColorEnabled: false,
		Registry:     reg,
		CollectSystem: func(_ context.Context, _ string) system.Snapshot {
			return system.Snapshot{
				OSDisplay:     "Ubuntu 22.04",
				OSUpdateHint:  "24.04 available",
				Arch:          "amd64",
				CPUPercent:    24.5,
				CPUAvailable:  true,
				MemUsedGB:     5.2,
				MemTotalGB:    16.0,
				MemPercent:    32.5,
				MemAvailable:  true,
				DiskPercent:   42.0,
				DiskUsedGB:    100.0,
				DiskTotalGB:   250.0,
				DiskAvailable: true,
				CPUTempC:      54.0,
				TempAvailable: true,
			}
		},
		AdvisoriesClient: &advisories.Client{
			Endpoint: "http://127.0.0.1:1",
		},
	}

	infoOut, err := reg.Dispatch(context.Background(), "info", env)
	if err != nil {
		t.Fatalf("info failed: %v", err)
	}
	for _, want := range []string{"Ubuntu 22.04", "24.04 available", "5.2 / 16.0 GB", "54.0°C"} {
		if !strings.Contains(infoOut.Body, want) {
			t.Errorf("info output missing %q:\n%s", want, infoOut.Body)
		}
	}

	advOut, err := reg.Dispatch(context.Background(), "advisories", env)
	if err != nil {
		t.Fatalf("advisories offline failed: %v", err)
	}
	if !strings.Contains(advOut.Body, "Offline") {
		t.Errorf("expected offline notice in advisories output:\n%s", advOut.Body)
	}

	helpOut, err := reg.Dispatch(context.Background(), "help", env)
	if err != nil || !strings.Contains(helpOut.Body, "scan") || !strings.Contains(helpOut.Body, "Tab") {
		t.Errorf("unexpected help output: err=%v body=%s", err, helpOut.Body)
	}

	clearOut, err := reg.Dispatch(context.Background(), "clear", env)
	if err != nil || clearOut.Action != ActionClear {
		t.Errorf("expected ActionClear, got %+v err=%v", clearOut, err)
	}

	exitOut, err := reg.Dispatch(context.Background(), "exit", env)
	if err != nil || exitOut.Action != ActionExit {
		t.Errorf("expected ActionExit, got %+v err=%v", exitOut, err)
	}

	if _, err := reg.Dispatch(context.Background(), "bogus", env); err == nil {
		t.Errorf("expected error for unknown command")
	}
}
