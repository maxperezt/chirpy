package main

import (
	"net/http"
)

func (ac *apiConfig) handlerReset(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "text/plain; charset=utf-8")

	if ac.platform != "dev" {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte("reset is only allowed in dev environment\n"))

		return
	}

	err := ac.db.Reset(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("couldn't delete users\n"))
		return
	}

	w.WriteHeader(http.StatusOK)
	ac.fileserverHits.Store(0)

	w.Write([]byte("hits reset to 0\n"))
	w.Write([]byte("deleted users"))
}
