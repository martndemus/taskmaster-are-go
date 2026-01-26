package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

// ----------------------------------------------------------------------------
// HTTP Request Helpers
// ----------------------------------------------------------------------------

// httpGet performs a GET request and returns the response.
func httpGet(t *testing.T, server *httptest.Server, path string) *http.Response {
	t.Helper()
	resp, err := http.Get(server.URL + path)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	return resp
}

// httpPostForm performs a POST request with form data and returns the response.
// Uses a client that doesn't follow redirects automatically.
func httpPostForm(t *testing.T, server *httptest.Server, path string, data url.Values) *http.Response {
	t.Helper()
	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	resp, err := client.PostForm(server.URL+path, data)
	if err != nil {
		t.Fatalf("POST %s: %v", path, err)
	}
	return resp
}

// ----------------------------------------------------------------------------
// Response Assertion Helpers
// ----------------------------------------------------------------------------

// expectStatus asserts the response has the expected status code.
func expectStatus(t *testing.T, resp *http.Response, want int) {
	t.Helper()
	if resp.StatusCode != want {
		t.Errorf("status = %d, want %d", resp.StatusCode, want)
	}
}

// expectHeader asserts the response has the expected header value.
func expectHeader(t *testing.T, resp *http.Response, name, want string) {
	t.Helper()
	got := resp.Header.Get(name)
	if got != want {
		t.Errorf("header %s = %q, want %q", name, got, want)
	}
}

// expectRedirect asserts the response has a Location header containing the pattern.
func expectRedirect(t *testing.T, resp *http.Response, pattern string) {
	t.Helper()
	location := resp.Header.Get("Location")
	if location == "" {
		t.Errorf("expected redirect, but no Location header")
		return
	}
	if !strings.Contains(location, pattern) {
		t.Errorf("redirect location = %q, want to contain %q", location, pattern)
	}
}

// ----------------------------------------------------------------------------
// HTML Parsing and Selector Helpers
// ----------------------------------------------------------------------------

// parseHTML parses the response body as HTML.
func parseHTML(t *testing.T, resp *http.Response) *goquery.Document {
	t.Helper()
	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if closeErr := resp.Body.Close(); closeErr != nil {
		t.Logf("warning: failed to close response body: %v", closeErr)
	}
	if err != nil {
		t.Fatalf("parse HTML: %v", err)
	}
	return doc
}

// selectorOpt is a functional option for selector assertions.
type selectorOpt func(t *testing.T, sel *goquery.Selection, selector string)

// expectSelector asserts that elements matching the selector exist and applies options.
func expectSelector(t *testing.T, doc *goquery.Document, selector string, opts ...selectorOpt) {
	t.Helper()
	sel := doc.Find(selector)
	if sel.Length() == 0 {
		t.Errorf("selector %q: not found", selector)
		return
	}
	for _, opt := range opts {
		opt(t, sel, selector)
	}
}

// ----------------------------------------------------------------------------
// Selector Options
// ----------------------------------------------------------------------------

// withText asserts the element's text content equals the expected value.
func withText(want string) selectorOpt {
	return func(t *testing.T, sel *goquery.Selection, selector string) {
		t.Helper()
		got := strings.TrimSpace(sel.Text())
		if got != want {
			t.Errorf("selector %q: text = %q, want %q", selector, got, want)
		}
	}
}

// containsText asserts the element's text content contains the substring.
func containsText(substring string) selectorOpt {
	return func(t *testing.T, sel *goquery.Selection, selector string) {
		t.Helper()
		text := sel.Text()
		if !strings.Contains(text, substring) {
			t.Errorf("selector %q: text %q does not contain %q", selector, text, substring)
		}
	}
}

// withAttr asserts the element has the expected attribute value.
func withAttr(name, want string) selectorOpt {
	return func(t *testing.T, sel *goquery.Selection, selector string) {
		t.Helper()
		got, exists := sel.Attr(name)
		if !exists {
			t.Errorf("selector %q: missing attribute %q", selector, name)
			return
		}
		if got != want {
			t.Errorf("selector %q: attr %s = %q, want %q", selector, name, got, want)
		}
	}
}

// hasAttr asserts the element has the given attribute (any value).
func hasAttr(name string) selectorOpt {
	return func(t *testing.T, sel *goquery.Selection, selector string) {
		t.Helper()
		_, exists := sel.Attr(name)
		if !exists {
			t.Errorf("selector %q: missing attribute %q", selector, name)
		}
	}
}
