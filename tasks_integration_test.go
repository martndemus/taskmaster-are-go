package main

import (
	"net/http"
	"net/url"
	"testing"
)

func TestCanVisitNewTaskPage(t *testing.T) {
	client := NewTestClient(t, NewRouter())
	defer client.Close()

	html := client.Get("/tasks/new").
		ExpectStatus(http.StatusOK).
		ExpectHeader("Content-Type", "text/html").
		ParseHTML()

	html.ExpectSelector("h1").WithText("Create New Task")
	html.ExpectSelector(`form[action="/tasks"]`).WithAttr("method", "POST")
	html.ExpectSelector(`input[name="title"]`).HasAttr("required")
	html.ExpectSelector(`textarea[name="description"]`)
	html.ExpectSelector(`button[type="submit"]`).WithText("Create Task")
}

func TestCanSubmitTaskFormAndRedirectToCreatedTaskPage(t *testing.T) {
	client := NewTestClient(t, NewRouter())
	defer client.Close()

	// Submit the form
	client.PostForm("/tasks", url.Values{
		"title":       {"My New Task"},
		"description": {"This is a task description"},
	}).
		ExpectStatus(http.StatusSeeOther).
		ExpectRedirect("/tasks/")
}

func TestFullTaskCreationFlow(t *testing.T) {
	store := NewTaskStore()
	client := NewTestClient(t, NewRouterWithStore(store))
	defer client.Close()

	// Step 1: Visit the new task page
	client.Get("/tasks/new").
		ExpectStatus(http.StatusOK).
		ParseHTML().
		ExpectSelector(`form[action="/tasks"]`)

	// Step 2: Submit the form
	response := client.PostForm("/tasks", url.Values{
		"title":       {"Buy groceries"},
		"description": {"Milk, eggs, bread"},
	})
	response.
		ExpectStatus(http.StatusSeeOther).
		ExpectRedirect("/tasks/1")

	// Step 3: Follow redirect to see the created task
	taskPage := response.FollowRedirect(client).
		ExpectStatus(http.StatusOK).
		ParseHTML()

	taskPage.ExpectSelector("h1").WithText("Buy groceries")
	taskPage.ExpectSelector(".task-description").ContainsText("Milk, eggs, bread")
}

func TestTaskFormRequiresTitle(t *testing.T) {
	client := NewTestClient(t, NewRouter())
	defer client.Close()

	// Submit form without title
	client.PostForm("/tasks", url.Values{
		"description": {"A description without a title"},
	}).
		ExpectStatus(http.StatusBadRequest)
}

func TestShowTaskPageNotFound(t *testing.T) {
	client := NewTestClient(t, NewRouter())
	defer client.Close()

	client.Get("/tasks/999").
		ExpectStatus(http.StatusNotFound)
}

func TestNewTaskPageHasFormFields(t *testing.T) {
	client := NewTestClient(t, NewRouter())
	defer client.Close()

	html := client.Get("/tasks/new").
		ExpectStatus(http.StatusOK).
		ParseHTML()

	// Verify all form elements exist with correct attributes
	html.ExpectSelector("form").
		WithAttr("action", "/tasks").
		WithAttr("method", "POST")

	html.ExpectSelector(`input#title`).
		WithAttr("name", "title").
		WithAttr("type", "text")

	html.ExpectSelector(`textarea#description`).
		WithAttr("name", "description")

	html.ExpectSelector(`label[for="title"]`).
		WithText("Title")

	html.ExpectSelector(`label[for="description"]`).
		WithText("Description")
}
