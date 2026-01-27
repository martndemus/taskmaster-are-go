// Package dashboard provides the dashboard/home page handler.
package dashboard

import (
	"log"
	"net/http"
)

// Handler handles requests to the home page.
func Handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte(`<html><body>Welcome<p>No tasks yet</p><a href="/tasks/new">New Task</a></body></html>`)); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}
