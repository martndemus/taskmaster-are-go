package main

import (
	"log"
	"net/http"

	"taskmaster-are-go/internal/app"
)

func main() {
	log.Fatal(http.ListenAndServe(":8080", app.NewRouter()))
}
