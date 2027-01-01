package main

import (
	"net/http"

	"github.com/maxperezt/chirpy/internal/auth"
)

func (ac *apiConfig) handlerRevoke(w http.ResponseWriter, r *http.Request) {
	refreshTokenString, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "missing refresh token")
		return
	}

	token, err := ac.db.RevokeRefreshToken(r.Context(), refreshTokenString)
	if !token.RevokedAt.Valid {
		respondWithError(w, http.StatusInternalServerError, "couldn't revoke refresh token")
		return
	}

	respondWithJSON(w, http.StatusNoContent, nil)
}
