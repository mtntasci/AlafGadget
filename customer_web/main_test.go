package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRootServesHTML(t *testing.T) {
	handler, err := newHandler()
	if err != nil {
		t.Fatalf("newHandler failed: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want 200", rec.Code)
	}

	ct := rec.Header().Get("Content-Type")
	if !strings.Contains(ct, "text/html") {
		t.Errorf("GET / Content-Type = %q, want text/html", ct)
	}

	body := rec.Body.String()
	if !strings.Contains(body, "AlafGadget") || !strings.Contains(body, "go install github.com/mtntasci/AlafGadget/cmd/alafgadget@latest") {
		t.Errorf("GET / body missing expected AlafGadget landing page content")
	}
}

func TestHealthzReturnsOKJSON(t *testing.T) {
	handler, err := newHandler()
	if err != nil {
		t.Fatalf("newHandler failed: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /healthz status = %d, want 200", rec.Code)
	}

	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("GET /healthz Content-Type = %q, want application/json", got)
	}

	if got := rec.Body.String(); got != `{"status":"ok"}` {
		t.Errorf("GET /healthz body = %q, want %q", got, `{"status":"ok"}`)
	}
}

func TestRunHealthcheckHelper(t *testing.T) {
	handler, err := newHandler()
	if err != nil {
		t.Fatalf("newHandler failed: %v", err)
	}

	ts := httptest.NewServer(handler)
	defer ts.Close()

	if err := runHealthcheck(ts.URL + "/healthz"); err != nil {
		t.Fatalf("runHealthcheck expected nil error, got %v", err)
	}
}
