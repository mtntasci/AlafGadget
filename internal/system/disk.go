package system

import (
	"context"
	"strings"

	"github.com/shirou/gopsutil/v4/disk"
)

func collectDisk(ctx context.Context, workDir string) (percent, usedGB, totalGB float64, ok bool) {
	target := strings.TrimSpace(workDir)
	if target == "" {
		target = "."
	}

	usage, err := disk.UsageWithContext(ctx, target)
	if err != nil || usage == nil || usage.Total == 0 {
		return 0, 0, 0, false
	}
	return usage.UsedPercent, float64(usage.Used) / bytesPerGiB, float64(usage.Total) / bytesPerGiB, true
}
