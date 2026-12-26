package system

import (
	"context"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
)

func collectCPU(ctx context.Context) (float64, bool) {
	pcts, err := cpu.PercentWithContext(ctx, 120*time.Millisecond, false)
	if err != nil || len(pcts) == 0 {
		return 0, false
	}
	pct := pcts[0]
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	return pct, true
}
