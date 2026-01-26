//go:build integration

package dashboard_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	u "taskmaster-are-go/integration/testutil"
	"taskmaster-are-go/internal/app"
)

func TestDashboardPageContainsLinkToNewTask(t *testing.T) {
	server := httptest.NewServer(app.NewRouter())
	defer server.Close()

	resp := u.HTTPGet(t, server, "/")
	u.ExpectStatus(t, resp, http.StatusOK)
	u.ExpectHeader(t, resp, "Content-Type", "text/html")

	doc := u.ParseHTML(t, resp)
	u.ExpectSelector(t, doc, `a[href="/tasks/new"]`)
}
