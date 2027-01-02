package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/google/uuid"
)

func (ac *apiConfig) handlePolkaUserUpgrade(w http.ResponseWriter, r *http.Request) {
	type requestBody struct {
		Event string `json:"event"`
		Data  struct {
			UserID string `json:"user_id"`
		} `json:"data"`
	}

	var reqBody requestBody
	if err := parseRequestBody(r, &reqBody); err != nil {
		log.Println(err)
		respondWithError(w, http.StatusBadRequest, "couldn't read create Polka request")
		return
	}

	if reqBody.Event != "user.upgraded" {
		respondWithJSON(w, http.StatusNoContent, nil)
		return
	}

	userID, err := uuid.Parse(reqBody.Data.UserID)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "user id isn't a valid UUID")
		return
	}

	_, err = ac.db.UpgradeUserToChirpyRed(r.Context(), userID)
	if err != nil {
		fmt.Println(err)
		respondWithError(w, http.StatusNotFound, "user not found")
		return
	}

	respondWithJSON(w, http.StatusNoContent, nil)
}
