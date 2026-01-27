// Package e2e contains end-to-end tests using Playwright.
package e2e

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/playwright-community/playwright-go"

	"taskmaster-are-go/internal/app"
)

func TestHealthcheckPageShowsHealthy(t *testing.T) {
	// Start a test server
	server := httptest.NewServer(app.NewRouter())
	defer server.Close()

	// Start Playwright
	pw, err := playwright.Run()
	if err != nil {
		t.Fatalf("could not start playwright: %v", err)
	}
	defer func() {
		if err := pw.Stop(); err != nil {
			t.Errorf("could not stop playwright: %v", err)
		}
	}()

	// Launch browser
	browser, err := pw.Chromium.Launch()
	if err != nil {
		t.Fatalf("could not launch browser: %v", err)
	}
	defer func() {
		if err := browser.Close(); err != nil {
			t.Errorf("could not close browser: %v", err)
		}
	}()

	// Create a new page
	page, err := browser.NewPage()
	if err != nil {
		t.Fatalf("could not create page: %v", err)
	}

	// Navigate to healthcheck endpoint
	resp, err := page.Goto(server.URL + "/healthcheck")
	if err != nil {
		t.Fatalf("could not navigate to healthcheck: %v", err)
	}

	// Check HTTP status
	if resp.Status() != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, resp.Status())
	}

	// Check page body contains "healthy"
	content, err := page.Content()
	if err != nil {
		t.Fatalf("could not get page content: %v", err)
	}

	if !strings.Contains(content, "healthy") {
		t.Errorf("expected page to contain 'healthy', got %q", content)
	}
}
