// Package advisories fetches recent public security advisories with strict timeouts
// and silent offline degradation. Zero local project data is ever transmitted.
package advisories

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

const (
	// DefaultEndpoint is the public GitHub Global Security Advisories API.
	DefaultEndpoint = "https://api.github.com/advisories?type=reviewed&per_page=30"

	// DefaultTimeout enforces fast, non-blocking degradation on slow or offline networks.
	DefaultTimeout = 2500 * time.Millisecond

	// DefaultWindowDays limits returned advisories to the last 10 days.
	DefaultWindowDays = 10
)

// Advisory represents a single public security advisory summary.
type Advisory struct {
	GHSAID      string
	CVEID       string
	Severity    string
	Package     string
	Ecosystem   string
	Summary     string
	PublishedAt time.Time
	URL         string
}

// FetchResult holds the advisories response or indicates offline/unavailable status.
type FetchResult struct {
	Items   []Advisory
	Offline bool
}

// Client fetches public security advisories without leaking any local project metadata.
type Client struct {
	Endpoint   string
	Timeout    time.Duration
	WindowDays int
	HTTPClient *http.Client
	Now        func() time.Time
}

// NewClient creates a Client configured with default endpoint and strict 2.5s timeout.
func NewClient() *Client {
	return &Client{
		Endpoint:   DefaultEndpoint,
		Timeout:    DefaultTimeout,
		WindowDays: DefaultWindowDays,
		Now:        time.Now,
	}
}

type ghAdvisoryResponse struct {
	GHSAID          string `json:"ghsa_id"`
	CVEID           string `json:"cve_id"`
	Severity        string `json:"severity"`
	Summary         string `json:"summary"`
	HTMLURL         string `json:"html_url"`
	PublishedAt     string `json:"published_at"`
	Vulnerabilities []struct {
		Package struct {
			Ecosystem string `json:"ecosystem"`
			Name      string `json:"name"`
		} `json:"package"`
	} `json:"vulnerabilities"`
}

// FetchRecent retrieves critical and high advisories published within the last WindowDays.
// If stacks is non-empty, advisories matching those ecosystems are prioritized locally;
// no stack or project information is ever sent over the network.
func (c *Client) FetchRecent(ctx context.Context, stacks []string, limit int) FetchResult {
	if ctx == nil {
		ctx = context.Background()
	}
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	endpoint := c.Endpoint
	if endpoint == "" {
		endpoint = DefaultEndpoint
	}
	windowDays := c.WindowDays
	if windowDays <= 0 {
		windowDays = DefaultWindowDays
	}
	if limit <= 0 {
		limit = 8
	}
	nowFn := c.Now
	if nowFn == nil {
		nowFn = time.Now
	}

	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return FetchResult{Offline: true}
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "alafgadget")

	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: timeout}
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return FetchResult{Offline: true}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return FetchResult{Offline: true}
	}

	var raw []ghAdvisoryResponse
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return FetchResult{Offline: true}
	}

	cutoff := nowFn().AddDate(0, 0, -windowDays)
	wantedEco := mapStacksToEcosystems(stacks)

	var (
		matched []Advisory
		general []Advisory
	)

	for _, r := range raw {
		sev := strings.ToLower(strings.TrimSpace(r.Severity))
		if sev != "critical" && sev != "high" {
			continue
		}

		pubTime, err := time.Parse(time.RFC3339, r.PublishedAt)
		if err != nil || pubTime.Before(cutoff) {
			continue
		}

		pkgName, eco := "", ""
		if len(r.Vulnerabilities) > 0 {
			pkgName = r.Vulnerabilities[0].Package.Name
			eco = strings.ToLower(strings.TrimSpace(r.Vulnerabilities[0].Package.Ecosystem))
		}

		adv := Advisory{
			GHSAID:      r.GHSAID,
			CVEID:       r.CVEID,
			Severity:    sev,
			Package:     pkgName,
			Ecosystem:   eco,
			Summary:     strings.TrimSpace(r.Summary),
			PublishedAt: pubTime,
			URL:         r.HTMLURL,
		}

		if len(wantedEco) > 0 && wantedEco[eco] {
			matched = append(matched, adv)
		} else {
			general = append(general, adv)
		}
	}

	combined := matched
	if len(combined) == 0 {
		combined = general
	}
	if len(combined) > limit {
		combined = combined[:limit]
	}

	return FetchResult{
		Items:   combined,
		Offline: false,
	}
}

func mapStacksToEcosystems(stacks []string) map[string]bool {
	out := make(map[string]bool)
	for _, s := range stacks {
		switch strings.ToLower(strings.TrimSpace(s)) {
		case "go":
			out["go"] = true
		case "nodejs":
			out["npm"] = true
		case "python":
			out["pip"] = true
		case "rust":
			out["rust"] = true
		case "php":
			out["composer"] = true
		case "ruby":
			out["rubygems"] = true
		}
	}
	return out
}
