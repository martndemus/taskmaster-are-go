package testutil

import (
	"net/http"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

// Document wraps a goquery document for HTML assertions.
type Document struct {
	*goquery.Document
}

// ParseHTML parses the response body as HTML and returns a Document.
func ParseHTML(t *testing.T, resp *http.Response) *Document {
	t.Helper()

	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("failed to close response body: %v", err)
		}
	}()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		t.Fatalf("failed to parse HTML: %v", err)
	}

	return &Document{doc}
}

// SelectorOption is a functional option for selector assertions.
type SelectorOption func(t *testing.T, sel *goquery.Selection)

// ExpectSelector asserts that the document contains an element matching the
// CSS selector, and applies any additional assertions via options.
func ExpectSelector(t *testing.T, doc *Document, selector string, opts ...SelectorOption) {
	t.Helper()

	sel := doc.Find(selector)
	if sel.Length() == 0 {
		t.Errorf("expected to find element matching %q, but found none", selector)
		return
	}

	for _, opt := range opts {
		opt(t, sel)
	}
}

// ExpectNoSelector asserts that the document does not contain an element
// matching the CSS selector.
func ExpectNoSelector(t *testing.T, doc *Document, selector string) {
	t.Helper()

	sel := doc.Find(selector)
	if sel.Length() > 0 {
		t.Errorf("expected no element matching %q, but found %d", selector, sel.Length())
	}
}

// WithText asserts that the element contains the expected text.
func WithText(want string) SelectorOption {
	return func(t *testing.T, sel *goquery.Selection) {
		t.Helper()

		got := strings.TrimSpace(sel.First().Text())
		if got != want {
			t.Errorf("unexpected text: got %q, want %q", got, want)
		}
	}
}

// WithTextContaining asserts that the element's text contains the expected substring.
func WithTextContaining(want string) SelectorOption {
	return func(t *testing.T, sel *goquery.Selection) {
		t.Helper()

		got := sel.First().Text()
		if !strings.Contains(got, want) {
			t.Errorf("expected text to contain %q, got %q", want, got)
		}
	}
}

// WithAttr asserts that the element has the expected attribute value.
func WithAttr(name, want string) SelectorOption {
	return func(t *testing.T, sel *goquery.Selection) {
		t.Helper()

		got, exists := sel.First().Attr(name)
		if !exists {
			t.Errorf("expected element to have attribute %q, but it was missing", name)
			return
		}
		if got != want {
			t.Errorf("unexpected %s attribute: got %q, want %q", name, got, want)
		}
	}
}

// HasAttr asserts that the element has the specified attribute (any value).
func HasAttr(name string) SelectorOption {
	return func(t *testing.T, sel *goquery.Selection) {
		t.Helper()

		_, exists := sel.First().Attr(name)
		if !exists {
			t.Errorf("expected element to have attribute %q, but it was missing", name)
		}
	}
}

// WithCount asserts that the selector matches exactly n elements.
func WithCount(n int) SelectorOption {
	return func(t *testing.T, sel *goquery.Selection) {
		t.Helper()

		if sel.Length() != n {
			t.Errorf("expected %d elements, but found %d", n, sel.Length())
		}
	}
}
