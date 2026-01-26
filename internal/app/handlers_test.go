package app

import (
	"net/http"
	"net/http/httptest"
	"testing"

	u "taskmaster-are-go/internal/testutil"
)

func TestRootReturns200(t *testing.T) {
	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(RootHandler)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}
}

func TestRootReturnsHTMLContent(t *testing.T) {
	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(RootHandler)

	handler.ServeHTTP(rr, req)

	// Check Content-Type is text/html
	contentType := rr.Header().Get("Content-Type")
	if contentType != "text/html" {
		t.Errorf("handler returned wrong content type: got %v want %v", contentType, "text/html")
	}

	// Check that response has content
	if rr.Body.Len() == 0 {
		t.Error("handler returned empty body, expected HTML content")
	}
}

func TestHealthcheckReturns200OK(t *testing.T) {
	req, err := http.NewRequest("GET", "/healthcheck", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(HealthcheckHandler)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	expected := "OK"
	if rr.Body.String() != expected {
		t.Errorf("handler returned unexpected body: got %v want %v", rr.Body.String(), expected)
	}
}

func TestRootContainsLinkToNewTask(t *testing.T) {
	rr := u.HTTPGet(t, http.HandlerFunc(RootHandler), "/")
	u.ExpectStatus(t, rr, http.StatusOK)
	u.ExpectHeader(t, rr, "Content-Type", "text/html")

	doc := u.ParseHTML(t, rr)
	u.ExpectSelector(t, doc, `a[href="/tasks/new"]`)
}
