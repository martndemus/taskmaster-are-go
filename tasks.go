package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
)

// Task represents a task in the system.
type Task struct {
	ID          int
	Title       string
	Description string
}

// TaskStore provides in-memory storage for tasks.
type TaskStore struct {
	mu     sync.RWMutex
	tasks  map[int]*Task
	nextID int
}

// NewTaskStore creates a new task store.
func NewTaskStore() *TaskStore {
	return &TaskStore{
		tasks:  make(map[int]*Task),
		nextID: 1,
	}
}

// Create adds a new task and returns its ID.
func (s *TaskStore) Create(title, description string) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := s.nextID
	s.nextID++
	s.tasks[id] = &Task{ID: id, Title: title, Description: description}
	return id
}

// Get retrieves a task by ID.
func (s *TaskStore) Get(id int) (*Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, ok := s.tasks[id]
	return task, ok
}

// TaskHandler handles task-related HTTP requests.
type TaskHandler struct {
	store *TaskStore
}

// NewTaskHandler creates a new task handler.
func NewTaskHandler(store *TaskStore) *TaskHandler {
	return &TaskHandler{store: store}
}

// NewTaskPage renders the form for creating a new task.
func (h *TaskHandler) NewTaskPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	html := `<!DOCTYPE html>
<html>
<head><title>New Task</title></head>
<body>
	<h1>Create New Task</h1>
	<form action="/tasks" method="POST">
		<div class="form-group">
			<label for="title">Title</label>
			<input type="text" id="title" name="title" required>
		</div>
		<div class="form-group">
			<label for="description">Description</label>
			<textarea id="description" name="description"></textarea>
		</div>
		<button type="submit">Create Task</button>
	</form>
</body>
</html>`
	if _, err := w.Write([]byte(html)); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}

// CreateTask handles task form submission.
func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	title := r.FormValue("title")
	description := r.FormValue("description")

	if title == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}

	id := h.store.Create(title, description)
	http.Redirect(w, r, fmt.Sprintf("/tasks/%d", id), http.StatusSeeOther)
}

// ShowTask renders a single task page.
func (h *TaskHandler) ShowTask(w http.ResponseWriter, r *http.Request) {
	// Extract task ID from path: /tasks/123
	path := strings.TrimPrefix(r.URL.Path, "/tasks/")
	var id int
	if _, err := fmt.Sscanf(path, "%d", &id); err != nil {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}

	task, ok := h.store.Get(id)
	if !ok {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	html := fmt.Sprintf(`<!DOCTYPE html>
<html>
<head><title>%s</title></head>
<body>
	<h1>%s</h1>
	<p class="task-description">%s</p>
	<a href="/tasks/new">Create Another Task</a>
</body>
</html>`, task.Title, task.Title, task.Description)

	if _, err := w.Write([]byte(html)); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}

// NewRouter creates a new HTTP router with all routes configured.
func NewRouter() http.Handler {
	store := NewTaskStore()
	taskHandler := NewTaskHandler(store)

	mux := http.NewServeMux()
	mux.HandleFunc("/", RootHandler)
	mux.HandleFunc("/healthcheck", HealthcheckHandler)
	mux.HandleFunc("/tasks/new", taskHandler.NewTaskPage)
	mux.HandleFunc("/tasks/", taskHandler.ShowTask)
	mux.HandleFunc("POST /tasks", taskHandler.CreateTask)

	return mux
}

// NewRouterWithStore creates a router with a provided store (for testing).
func NewRouterWithStore(store *TaskStore) http.Handler {
	taskHandler := NewTaskHandler(store)

	mux := http.NewServeMux()
	mux.HandleFunc("/", RootHandler)
	mux.HandleFunc("/healthcheck", HealthcheckHandler)
	mux.HandleFunc("/tasks/new", taskHandler.NewTaskPage)
	mux.HandleFunc("/tasks/", taskHandler.ShowTask)
	mux.HandleFunc("POST /tasks", taskHandler.CreateTask)

	return mux
}
