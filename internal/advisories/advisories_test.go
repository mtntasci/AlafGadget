package advisories

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestClientFetchRecentOnlineAndPrivacy(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify no local project metadata is leaked in query or headers.
		if r.URL.RawQuery != "" {
			t.Errorf("unexpected query params sent to advisory server: %q", r.URL.RawQuery)
		}
		if r.Header.Get("User-Agent") != "alafgadget" {
			t.Errorf("User-Agent = %q, want alafgadget", r.Header.Get("User-Agent"))
		}

		payload := []map[string]any{
			{
				"ghsa_id":      "GHSA-1111-2222-3333",
				"cve_id":       "CVE-2026-0001",
				"severity":     "critical",
				"summary":      "Critical Go stdlib issue",
				"html_url":     "https://github.com/advisories/GHSA-1111-2222-3333",
				"published_at": now.AddDate(0, 0, -2).Format(time.RFC3339),
				"vulnerabilities": []map[string]any{
					{"package": map[string]string{"ecosystem": "go", "name": "golang.org/x/net"}},
				},
			},
			{
				"ghsa_id":      "GHSA-4444-5555-6666",
				"cve_id":       "CVE-2026-0002",
				"severity":     "high",
				"summary":      "Old advisory beyond 10 days",
				"html_url":     "https://github.com/advisories/GHSA-4444-5555-6666",
				"published_at": now.AddDate(0, 0, -20).Format(time.RFC3339),
				"vulnerabilities": []map[string]any{
					{"package": map[string]string{"ecosystem": "go", "name": "old/pkg"}},
				},
			},
			{
				"ghsa_id":      "GHSA-7777-8888-9999",
				"cve_id":       "CVE-2026-0003",
				"severity":     "medium",
				"summary":      "Medium severity should be skipped",
				"html_url":     "https://github.com/advisories/GHSA-7777-8888-9999",
				"published_at": now.AddDate(0, 0, -1).Format(time.RFC3339),
				"vulnerabilities": []map[string]any{
					{"package": map[string]string{"ecosystem": "go", "name": "med/pkg"}},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload)
	}))
	defer ts.Close()

	c := &Client{
		Endpoint:   ts.URL,
		Timeout:    2 * time.Second,
		WindowDays: 10,
		Now:        func() time.Time { return now },
	}

	res := c.FetchRecent(context.Background(), []string{"go"}, 5)
	if res.Offline {
		t.Fatalf("expected Offline=false on healthy server")
	}
	if len(res.Items) != 1 {
		t.Fatalf("expected 1 recent critical Go advisory, got %d (%+v)", len(res.Items), res.Items)
	}
	if res.Items[0].GHSAID != "GHSA-1111-2222-3333" || res.Items[0].Package != "golang.org/x/net" {
		t.Errorf("unexpected advisory item: %+v", res.Items[0])
	}
}

func TestClientFetchRecentTimeoutReturnsOffline(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	c := &Client{
		Endpoint: ts.URL,
		Timeout:  50 * time.Millisecond,
	}

	res := c.FetchRecent(context.Background(), nil, 5)
	if !res.Offline {
		t.Fatalf("expected Offline=true on timeout, got %+v", res)
	}
}

func TestClientFetchRecentUnreachableReturnsOffline(t *testing.T) {
	// Start and immediately close a server to get a guaranteed refused port.
	ts := httptest.NewServer(http.NewServeMux())
	closedURL := ts.URL
	ts.Close()

	c := &Client{
		Endpoint: closedURL,
		Timeout:  500 * time.Millisecond,
	}

	res := c.FetchRecent(context.Background(), nil, 5)
	if !res.Offline {
		t.Fatalf("expected Offline=true on unreachable server, got %+v", res)
	}
}
