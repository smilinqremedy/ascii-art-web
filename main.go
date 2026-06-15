package main

import (
	"log"
	"net/http"

	"ascii-art-web/handlers"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/", handlers.HomeHandler)
	mux.HandleFunc("/ascii-art", handlers.AsciiHandler)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	log.Println("Server running on :8080")

	err := server.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}