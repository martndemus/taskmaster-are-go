package main

import (
	"log"
	"net/http"
)

func RootHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte("<html><body>Welcome</body></html>")); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}

func HealthcheckHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte("OK")); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}

func main() {
	http.HandleFunc("/", RootHandler)
	http.HandleFunc("/healthcheck", HealthcheckHandler)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
