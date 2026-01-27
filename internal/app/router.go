package app

import (
	"net/http"

	"taskmaster-are-go/internal/app/handlers/dashboard"
	"taskmaster-are-go/internal/app/handlers/healthcheck"
)

// NewRouter returns a configured HTTP handler with all routes.
func NewRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", dashboard.Handler)
	mux.HandleFunc("/healthcheck", healthcheck.Handler)
	return mux
}
