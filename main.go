package main

import (
	"log"
	"net/http"
	"sync/atomic"
	"time"
)

type apiConfig struct {
	fileserverHits atomic.Int32
}

func (ac *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ac.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func main() {
	const port = ":8080"
	const filepathRoot = "."

	config := apiConfig{}

	serveMux := http.NewServeMux()
	serveMux.Handle("/app/", http.StripPrefix("/app", config.middlewareMetricsInc(http.FileServer(http.Dir(filepathRoot)))))
	serveMux.HandleFunc("/healthz", handlerReadiness)
	serveMux.HandleFunc("/metrics", config.handlerMetrics)
	serveMux.HandleFunc("/reset", config.handlerReset)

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
