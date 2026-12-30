package main

import (
	"log"
	"net/http"
)

func (ac *apiConfig) handlerReset(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	ac.fileserverHits.Store(0)

	_, err := w.Write([]byte("Hits reset to 0\n"))
	if err != nil {
		log.Printf("couldn't write reset body: %v", err)
	}
}
