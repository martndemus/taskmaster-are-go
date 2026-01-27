// Package healthcheck provides the healthcheck endpoint handler.
package healthcheck

import (
	"log"
	"net/http"
)

// Handler handles healthcheck requests.
func Handler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte("OK")); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}
