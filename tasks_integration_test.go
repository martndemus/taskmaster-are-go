package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestCanVisitNewTaskPage(t *testing.T) {
	server := httptest.NewServer(NewRouter())
	defer server.Close()

	resp := httpGet(t, server, "/tasks/new")
	expectStatus(t, resp, http.StatusOK)
	expectHeader(t, resp, "Content-Type", "text/html")

	doc := parseHTML(t, resp)
	expectSelector(t, doc, "h1", withText("Create New Task"))
	expectSelector(t, doc, `form[action="/tasks"]`, withAttr("method", "POST"))
	expectSelector(t, doc, `input[name="title"]`, hasAttr("required"))
	expectSelector(t, doc, `textarea[name="description"]`)
	expectSelector(t, doc, `button[type="submit"]`, withText("Create Task"))
}

func TestCanSubmitTaskFormAndRedirectToCreatedTaskPage(t *testing.T) {
	server := httptest.NewServer(NewRouter())
	defer server.Close()

	resp := httpPostForm(t, server, "/tasks", url.Values{
		"title":       {"My New Task"},
		"description": {"This is a task description"},
	})
	expectStatus(t, resp, http.StatusSeeOther)
	expectRedirect(t, resp, "/tasks/")
}

func TestFullTaskCreationFlow(t *testing.T) {
	store := NewTaskStore()
	server := httptest.NewServer(NewRouterWithStore(store))
	defer server.Close()

	// Step 1: Visit the new task page
	resp := httpGet(t, server, "/tasks/new")
	expectStatus(t, resp, http.StatusOK)
	doc := parseHTML(t, resp)
	expectSelector(t, doc, `form[action="/tasks"]`)

	// Step 2: Submit the form
	resp = httpPostForm(t, server, "/tasks", url.Values{
		"title":       {"Buy groceries"},
		"description": {"Milk, eggs, bread"},
	})
	expectStatus(t, resp, http.StatusSeeOther)
	expectRedirect(t, resp, "/tasks/1")

	// Step 3: Follow redirect to see the created task
	resp = httpGet(t, server, resp.Header.Get("Location"))
	expectStatus(t, resp, http.StatusOK)
	doc = parseHTML(t, resp)
	expectSelector(t, doc, "h1", withText("Buy groceries"))
	expectSelector(t, doc, ".task-description", containsText("Milk, eggs, bread"))
}

func TestTaskFormRequiresTitle(t *testing.T) {
	server := httptest.NewServer(NewRouter())
	defer server.Close()

	resp := httpPostForm(t, server, "/tasks", url.Values{
		"description": {"A description without a title"},
	})
	expectStatus(t, resp, http.StatusBadRequest)
}

func TestShowTaskPageNotFound(t *testing.T) {
	server := httptest.NewServer(NewRouter())
	defer server.Close()

	resp := httpGet(t, server, "/tasks/999")
	expectStatus(t, resp, http.StatusNotFound)
}

func TestNewTaskPageHasFormFields(t *testing.T) {
	server := httptest.NewServer(NewRouter())
	defer server.Close()

	resp := httpGet(t, server, "/tasks/new")
	expectStatus(t, resp, http.StatusOK)
	doc := parseHTML(t, resp)

	// Verify all form elements exist with correct attributes
	expectSelector(t, doc, "form", withAttr("action", "/tasks"), withAttr("method", "POST"))
	expectSelector(t, doc, `input#title`, withAttr("name", "title"), withAttr("type", "text"))
	expectSelector(t, doc, `textarea#description`, withAttr("name", "description"))
	expectSelector(t, doc, `label[for="title"]`, withText("Title"))
	expectSelector(t, doc, `label[for="description"]`, withText("Description"))
}
