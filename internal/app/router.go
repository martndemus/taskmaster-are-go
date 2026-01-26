package app

import "net/http"

// NewRouter returns a configured HTTP handler with all routes.
func NewRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", RootHandler)
	mux.HandleFunc("/healthcheck", HealthcheckHandler)
	return mux
}
