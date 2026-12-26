// Package system provides fault-tolerant, cross-platform host telemetry powered by gopsutil/v4.
package system

import (
	"context"
	"runtime"
	"time"
)

// Snapshot holds point-in-time host telemetry. Every optional metric carries an Available flag
// so callers can cleanly omit unsupported or restricted readings without failing.
type Snapshot struct {
	OSDisplay     string
	OSUpdateHint  string
	Arch          string
	Hostname      string
	CPUPercent    float64
	CPUAvailable  bool
	MemUsedGB     float64
	MemTotalGB    float64
	MemPercent    float64
	MemAvailable  bool
	DiskPercent   float64
	DiskUsedGB    float64
	DiskTotalGB   float64
	DiskAvailable bool
	CPUTempC      float64
	TempAvailable bool
}

// Collect gathers a best-effort system Snapshot for workDir.
// Hardware or permission errors are absorbed gracefully so Collect never fails or panics.
func Collect(ctx context.Context, workDir string) Snapshot {
	if ctx == nil {
		ctx = context.Background()
	}
	collectCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	snap := Snapshot{
		OSDisplay: runtime.GOOS,
		Arch:      runtime.GOARCH,
	}

	if osDisp, hint, hostname, ok := collectOS(collectCtx); ok {
		snap.OSDisplay = osDisp
		snap.OSUpdateHint = hint
		snap.Hostname = hostname
	}

	if cpuPct, ok := collectCPU(collectCtx); ok {
		snap.CPUPercent = cpuPct
		snap.CPUAvailable = true
	}

	if usedGB, totalGB, pct, ok := collectMemory(collectCtx); ok {
		snap.MemUsedGB = usedGB
		snap.MemTotalGB = totalGB
		snap.MemPercent = pct
		snap.MemAvailable = true
	}

	if pct, usedGB, totalGB, ok := collectDisk(collectCtx, workDir); ok {
		snap.DiskPercent = pct
		snap.DiskUsedGB = usedGB
		snap.DiskTotalGB = totalGB
		snap.DiskAvailable = true
	}

	if tempC, ok := collectTemperature(collectCtx); ok {
		snap.CPUTempC = tempC
		snap.TempAvailable = true
	}

	return snap
}
