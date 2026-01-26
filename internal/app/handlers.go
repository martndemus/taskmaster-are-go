// Package app provides the HTTP handlers and router for the application.
package app

import (
	"log"
	"net/http"
)

// RootHandler handles requests to the home page.
func RootHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte(`<html><body>Welcome<a href="/tasks/new">New Task</a></body></html>`)); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}

// HealthcheckHandler handles healthcheck requests.
func HealthcheckHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte("OK")); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}
