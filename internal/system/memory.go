package system

import (
	"context"

	"github.com/shirou/gopsutil/v4/mem"
)

const bytesPerGiB = 1024.0 * 1024.0 * 1024.0

func collectMemory(ctx context.Context) (usedGB, totalGB, percent float64, ok bool) {
	vm, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil || vm == nil || vm.Total == 0 {
		return 0, 0, 0, false
	}
	return float64(vm.Used) / bytesPerGiB, float64(vm.Total) / bytesPerGiB, vm.UsedPercent, true
}
