package main

import (
	"log"
	"net/http"
	"time"
)

func main() {
	const port = ":8080"
	const filepathRoot = "."

	serveMux := http.NewServeMux()
	serveMux.Handle("/", http.FileServer(http.Dir(filepathRoot)))

	server := http.Server{
		Addr:           port,
		Handler:        serveMux,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	log.Printf("Serving files from %s on port: %s\n", filepathRoot, port)
	log.Fatal(server.ListenAndServe())
}
