// Package healthcheck provides the healthcheck endpoint handler.
package healthcheck

import (
	"log"
	"net/http"
)

// Handler handles healthcheck requests.
func Handler(w http.ResponseWriter, r *http.Request) {
	accept := r.Header.Get("Accept")

	if accept == "application/json" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"status":"healthy"}`)); err != nil {
			log.Printf("failed to write response: %v", err)
		}
		return
	}

	if accept == "text/html" {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`<!DOCTYPE html><html><head><title>Health Check</title></head><body><h1>healthy</h1></body></html>`)); err != nil {
			log.Printf("failed to write response: %v", err)
		}
		return
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte("healthy")); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}
