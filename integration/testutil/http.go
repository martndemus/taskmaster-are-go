// Package testutil provides test helpers for HTTP integration tests.
package testutil

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// HTTPGet performs a GET request to the given path on the test server.
func HTTPGet(t *testing.T, server *httptest.Server, path string) *http.Response {
	t.Helper()

	resp, err := server.Client().Get(server.URL + path)
	if err != nil {
		t.Fatalf("failed to GET %s: %v", path, err)
	}

	return resp
}

// ExpectStatus asserts that the response has the expected status code.
func ExpectStatus(t *testing.T, resp *http.Response, want int) {
	t.Helper()

	if resp.StatusCode != want {
		t.Errorf("unexpected status code: got %d, want %d", resp.StatusCode, want)
	}
}

// ExpectHeader asserts that the response has the expected header value.
func ExpectHeader(t *testing.T, resp *http.Response, key, want string) {
	t.Helper()

	got := resp.Header.Get(key)
	if got != want {
		t.Errorf("unexpected %s header: got %q, want %q", key, got, want)
	}
}
