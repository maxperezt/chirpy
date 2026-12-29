package main

import (
	"fmt"
	"log"
	"net/http"
)

func (ac *apiConfig) handlerMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	bodyText := fmt.Sprintf("Hits: %d\n", ac.fileserverHits.Load())
	_, err := w.Write([]byte(bodyText))
	if err != nil {
		log.Printf("couldn't write hits: %v", err)
	}
}

func (ac *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ac.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}
