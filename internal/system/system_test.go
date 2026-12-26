package system

import (
	"context"
	"runtime"
	"testing"
)

func TestCollectReturnsValidSnapshot(t *testing.T) {
	snap := Collect(context.Background(), ".")

	if snap.OSDisplay == "" {
		t.Errorf("expected non-empty OSDisplay")
	}
	if snap.Arch != runtime.GOARCH {
		t.Errorf("Arch = %q, want %q", snap.Arch, runtime.GOARCH)
	}
	if snap.MemAvailable && (snap.MemTotalGB <= 0 || snap.MemUsedGB < 0) {
		t.Errorf("invalid memory values: used=%.2f total=%.2f", snap.MemUsedGB, snap.MemTotalGB)
	}
	if snap.DiskAvailable && (snap.DiskPercent < 0 || snap.DiskPercent > 100) {
		t.Errorf("invalid disk percent: %.2f", snap.DiskPercent)
	}
}

func TestCollectHandlesCanceledContextGracefully(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	snap := Collect(ctx, "nonexistent-path-should-not-panic")
	if snap.Arch != runtime.GOARCH || snap.OSDisplay == "" {
		t.Errorf("expected safe fallback snapshot on canceled context, got %+v", snap)
	}
}

func TestComputeOSUpdateHintAndFormat(t *testing.T) {
	tests := []struct {
		platform string
		version  string
		wantHint string
	}{
		{"ubuntu", "22.04", "24.04 available"},
		{"ubuntu", "24.04", ""},
		{"debian", "11", "12 available"},
		{"darwin", "14.5", "15 available"},
		{"Microsoft Windows 10 Pro", "10.0.19045", "Windows 11 available"},
		{"Microsoft Windows 11 Pro", "10.0.22631", ""},
	}

	for _, tc := range tests {
		if got := computeOSUpdateHint(tc.platform, tc.version); got != tc.wantHint {
			t.Errorf("computeOSUpdateHint(%q, %q) = %q, want %q", tc.platform, tc.version, got, tc.wantHint)
		}
	}

	if got := formatOSDisplay("ubuntu", "22.04", "linux"); got != "Ubuntu 22.04" {
		t.Errorf("formatOSDisplay(ubuntu, 22.04) = %q, want Ubuntu 22.04", got)
	}
	if got := formatOSDisplay("Microsoft Windows 11 Pro", "10.0", "windows"); got != "Windows 11 Pro" {
		t.Errorf("formatOSDisplay(Windows 11) = %q, want Windows 11 Pro", got)
	}
}
