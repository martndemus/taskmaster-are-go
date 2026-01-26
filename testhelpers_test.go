package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

// TestClient provides a fluent API for HTTP integration testing.
type TestClient struct {
	t      *testing.T
	server *httptest.Server
	client *http.Client
}

// NewTestClient creates a new test client with the given handler.
func NewTestClient(t *testing.T, handler http.Handler) *TestClient {
	t.Helper()
	server := httptest.NewServer(handler)

	// Create a client that doesn't follow redirects automatically
	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	return &TestClient{
		t:      t,
		server: server,
		client: client,
	}
}

// Close shuts down the test server.
func (c *TestClient) Close() {
	c.server.Close()
}

// Get performs a GET request to the given path.
func (c *TestClient) Get(path string) *Response {
	c.t.Helper()
	resp, err := c.client.Get(c.server.URL + path)
	if err != nil {
		c.t.Fatalf("GET %s failed: %v", path, err)
	}
	return &Response{t: c.t, resp: resp, path: path, method: "GET"}
}

// PostForm performs a POST request with form data.
func (c *TestClient) PostForm(path string, data url.Values) *Response {
	c.t.Helper()
	req, err := http.NewRequest("POST", c.server.URL+path, strings.NewReader(data.Encode()))
	if err != nil {
		c.t.Fatalf("failed to create POST request: %v", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.client.Do(req)
	if err != nil {
		c.t.Fatalf("POST %s failed: %v", path, err)
	}
	return &Response{t: c.t, resp: resp, path: path, method: "POST"}
}

// Response wraps an HTTP response with fluent assertion methods.
type Response struct {
	t      *testing.T
	resp   *http.Response
	body   []byte
	path   string
	method string
}

// ExpectStatus asserts the response has the expected status code.
func (r *Response) ExpectStatus(code int) *Response {
	r.t.Helper()
	if r.resp.StatusCode != code {
		r.t.Errorf("%s %s: expected status %d, got %d", r.method, r.path, code, r.resp.StatusCode)
	}
	return r
}

// ExpectRedirect asserts the response is a redirect to the given pattern.
func (r *Response) ExpectRedirect(pattern string) *Response {
	r.t.Helper()
	location := r.resp.Header.Get("Location")
	if location == "" {
		r.t.Errorf("%s %s: expected redirect, but no Location header", r.method, r.path)
		return r
	}
	if !strings.Contains(location, pattern) {
		r.t.Errorf("%s %s: expected redirect to contain %q, got %q", r.method, r.path, pattern, location)
	}
	return r
}

// FollowRedirect follows the redirect and returns a new Response.
func (r *Response) FollowRedirect(client *TestClient) *Response {
	r.t.Helper()
	location := r.resp.Header.Get("Location")
	if location == "" {
		r.t.Fatalf("%s %s: cannot follow redirect, no Location header", r.method, r.path)
	}
	return client.Get(location)
}

// ExpectHeader asserts the response has the expected header value.
func (r *Response) ExpectHeader(name, value string) *Response {
	r.t.Helper()
	got := r.resp.Header.Get(name)
	if got != value {
		r.t.Errorf("%s %s: expected header %s=%q, got %q", r.method, r.path, name, value, got)
	}
	return r
}

func (r *Response) readBody() []byte {
	if r.body == nil {
		var err error
		r.body, err = io.ReadAll(r.resp.Body)
		if closeErr := r.resp.Body.Close(); closeErr != nil {
			r.t.Logf("warning: failed to close response body: %v", closeErr)
		}
		if err != nil {
			r.t.Fatalf("failed to read response body: %v", err)
		}
	}
	return r.body
}

// ExpectBodyContains asserts the response body contains the given substring.
func (r *Response) ExpectBodyContains(substring string) *Response {
	r.t.Helper()
	body := string(r.readBody())
	if !strings.Contains(body, substring) {
		r.t.Errorf("%s %s: expected body to contain %q", r.method, r.path, substring)
	}
	return r
}

// ParseHTML parses the response body as HTML for CSS selector assertions.
func (r *Response) ParseHTML() *HTMLDocument {
	r.t.Helper()
	body := r.readBody()
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		r.t.Fatalf("failed to parse HTML: %v", err)
	}
	return &HTMLDocument{t: r.t, doc: doc}
}

// HTMLDocument wraps a goquery document for fluent CSS selector assertions.
type HTMLDocument struct {
	t   *testing.T
	doc *goquery.Document
}

// ExpectSelector asserts that elements matching the CSS selector exist.
func (h *HTMLDocument) ExpectSelector(selector string) *Selection {
	h.t.Helper()
	sel := h.doc.Find(selector)
	if sel.Length() == 0 {
		h.t.Errorf("expected to find selector %q, but no elements matched", selector)
	}
	return &Selection{t: h.t, sel: sel, selector: selector}
}

// ExpectNoSelector asserts that no elements match the CSS selector.
func (h *HTMLDocument) ExpectNoSelector(selector string) *HTMLDocument {
	h.t.Helper()
	if h.doc.Find(selector).Length() > 0 {
		h.t.Errorf("expected NOT to find selector %q, but it was present", selector)
	}
	return h
}

// Selection wraps a goquery selection for fluent assertions.
type Selection struct {
	t        *testing.T
	sel      *goquery.Selection
	selector string
}

// WithCount asserts the selection contains exactly n elements.
func (s *Selection) WithCount(expected int) *Selection {
	s.t.Helper()
	if s.sel.Length() != expected {
		s.t.Errorf("expected %d elements for %q, got %d", expected, s.selector, s.sel.Length())
	}
	return s
}

// WithText asserts the selection's text content equals the expected value.
func (s *Selection) WithText(expected string) *Selection {
	s.t.Helper()
	text := strings.TrimSpace(s.sel.Text())
	if text != expected {
		s.t.Errorf("expected %q to have text %q, got %q", s.selector, expected, text)
	}
	return s
}

// ContainsText asserts the selection's text content contains the substring.
func (s *Selection) ContainsText(substring string) *Selection {
	s.t.Helper()
	text := s.sel.Text()
	if !strings.Contains(text, substring) {
		s.t.Errorf("expected %q to contain text %q, got %q", s.selector, substring, text)
	}
	return s
}

// WithAttr asserts the selection has the expected attribute value.
func (s *Selection) WithAttr(name, expected string) *Selection {
	s.t.Helper()
	val, exists := s.sel.Attr(name)
	if !exists {
		s.t.Errorf("expected %q to have attribute %q, but it was missing", s.selector, name)
		return s
	}
	if val != expected {
		s.t.Errorf("expected %q attribute %q to be %q, got %q", s.selector, name, expected, val)
	}
	return s
}

// HasAttr asserts the selection has the given attribute (any value).
func (s *Selection) HasAttr(name string) *Selection {
	s.t.Helper()
	_, exists := s.sel.Attr(name)
	if !exists {
		s.t.Errorf("expected %q to have attribute %q", s.selector, name)
	}
	return s
}
