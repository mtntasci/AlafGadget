package system

import (
	"context"
	"fmt"
	"runtime"
	"strings"

	"github.com/shirou/gopsutil/v4/host"
)

func collectOS(ctx context.Context) (display, updateHint, hostname string, ok bool) {
	info, err := host.InfoWithContext(ctx)
	if err != nil || info == nil {
		return "", "", "", false
	}

	display = formatOSDisplay(info.Platform, info.PlatformVersion, info.OS)
	updateHint = computeOSUpdateHint(info.Platform, info.PlatformVersion)
	return display, updateHint, info.Hostname, true
}

func formatOSDisplay(platform, version, fallbackOS string) string {
	p := strings.TrimSpace(platform)
	v := strings.TrimSpace(version)

	if p == "" {
		p = fallbackOS
	}
	if p == "" {
		p = runtime.GOOS
	}

	lower := strings.ToLower(p)
	switch {
	case strings.Contains(lower, "darwin") || strings.Contains(lower, "macos"):
		p = "macOS"
	case strings.Contains(lower, "ubuntu"):
		p = "Ubuntu"
	case strings.Contains(lower, "debian"):
		p = "Debian"
	case strings.Contains(lower, "fedora"):
		p = "Fedora"
	case strings.Contains(lower, "alpine"):
		p = "Alpine"
	case strings.Contains(lower, "arch"):
		p = "Arch Linux"
	case strings.Contains(lower, "microsoft windows"):
		// gopsutil often returns "Microsoft Windows 11 Pro" in platform.
		p = strings.TrimPrefix(p, "Microsoft ")
		return p
	default:
		if len(p) > 0 {
			p = strings.ToUpper(p[:1]) + p[1:]
		}
	}

	if v != "" && !strings.Contains(p, v) {
		return fmt.Sprintf("%s %s", p, v)
	}
	return p
}

// computeOSUpdateHint returns an informational upgrade hint for well-known older major releases.
func computeOSUpdateHint(platform, version string) string {
	lowerP := strings.ToLower(strings.TrimSpace(platform))
	v := strings.TrimSpace(version)

	switch {
	case strings.Contains(lowerP, "ubuntu"):
		if strings.HasPrefix(v, "20.04") || strings.HasPrefix(v, "22.04") {
			return "24.04 available"
		}
	case strings.Contains(lowerP, "debian"):
		if strings.HasPrefix(v, "10") || strings.HasPrefix(v, "11") {
			return "12 available"
		}
	case strings.Contains(lowerP, "darwin") || strings.Contains(lowerP, "macos"):
		if strings.HasPrefix(v, "13.") || strings.HasPrefix(v, "14.") {
			return "15 available"
		}
	case strings.Contains(lowerP, "windows 10"):
		return "Windows 11 available"
	}

	return ""
}
