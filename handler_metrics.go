package main

import (
	"fmt"
	"log"
	"net/http"
)

func (ac *apiConfig) handlerMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	htmlBody := fmt.Sprintf(`<html>
	<body>
		<h1>Welcome, Chirpy Admin</h1>
	    <p>Chirpy has been visited %d times!</p>
	</body>
</html>`, ac.fileserverHits.Load())

	_, err := w.Write([]byte(htmlBody))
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
