// Package app provides the HTTP handlers and router for the application.
package app

import (
	"log"
	"net/http"
)

// HealthcheckHandler handles healthcheck requests.
func HealthcheckHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte("OK")); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}
