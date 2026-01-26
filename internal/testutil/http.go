// Package testutil provides test helpers for HTTP unit tests.
package testutil

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// HTTPGet performs a GET request to the handler and returns the recorder.
func HTTPGet(t *testing.T, handler http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()

	req, err := http.NewRequest("GET", path, nil)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	return rr
}

// ExpectStatus asserts that the recorder has the expected status code.
func ExpectStatus(t *testing.T, rr *httptest.ResponseRecorder, want int) {
	t.Helper()

	if rr.Code != want {
		t.Errorf("unexpected status code: got %d, want %d", rr.Code, want)
	}
}

// ExpectHeader asserts that the recorder has the expected header value.
func ExpectHeader(t *testing.T, rr *httptest.ResponseRecorder, key, want string) {
	t.Helper()

	got := rr.Header().Get(key)
	if got != want {
		t.Errorf("unexpected %s header: got %q, want %q", key, got, want)
	}
}
