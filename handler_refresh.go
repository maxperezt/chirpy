package main

import (
	"log"
	"net/http"
	"time"

	"github.com/maxperezt/chirpy/internal/auth"
)

func (ac *apiConfig) handlerRefresh(w http.ResponseWriter, r *http.Request) {
	const errorInvalidToken = "invalid refresh token"

	type responseBody struct {
		Token string `json:"token"`
	}

	refreshTokenString, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, errorInvalidToken)
		return
	}
	refreshToken, err := ac.db.GetRefreshToken(r.Context(), refreshTokenString)
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusUnauthorized, errorInvalidToken)
		return
	}
	if refreshToken.RevokedAt.Valid || time.Now().UTC().After(refreshToken.ExpiresAt) {
		respondWithError(w, http.StatusUnauthorized, "expired or revoked refresh token")
		return
	}

	token, err := auth.MakeJWT(refreshToken.UserID, ac.signingSecret, ac.tokenDuration)
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, "couldn't refresh token")
		return
	}

	respondWithJSON(w, http.StatusOK, responseBody{
		Token: token,
	})

}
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
