package main

import (
	"log"
	"net/http"
)

func HealthcheckHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("OK"))
}

func main() {
	http.HandleFunc("/healthcheck", HealthcheckHandler)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
