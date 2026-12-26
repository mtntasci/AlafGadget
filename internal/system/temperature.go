package system

import (
	"context"
	"strings"

	"github.com/shirou/gopsutil/v4/sensors"
)

func collectTemperature(ctx context.Context) (float64, bool) {
	temps, err := sensors.TemperaturesWithContext(ctx)
	if err != nil || len(temps) == 0 {
		return 0, false
	}

	// Prefer explicit CPU package or core thermal sensors when available.
	preferredKeywords := []string{"package", "coretemp", "k10temp", "tctl", "cpu"}
	for _, kw := range preferredKeywords {
		for _, t := range temps {
			if t.Temperature > 0 && t.Temperature < 120 && strings.Contains(strings.ToLower(t.SensorKey), kw) {
				return t.Temperature, true
			}
		}
	}

	for _, t := range temps {
		if t.Temperature > 0 && t.Temperature < 120 {
			return t.Temperature, true
		}
	}

	return 0, false
}
