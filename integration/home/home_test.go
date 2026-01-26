//go:build integration

package home_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"taskmaster-are-go/integration/testutil"
	"taskmaster-are-go/internal/app"
)

func TestHomePageContainsLinkToNewTask(t *testing.T) {
	server := httptest.NewServer(app.NewRouter())
	defer server.Close()

	resp := testutil.HTTPGet(t, server, "/")
	testutil.ExpectStatus(t, resp, http.StatusOK)
	testutil.ExpectHeader(t, resp, "Content-Type", "text/html")

	doc := testutil.ParseHTML(t, resp)
	testutil.ExpectSelector(t, doc, `a[href="/tasks/new"]`)
}
