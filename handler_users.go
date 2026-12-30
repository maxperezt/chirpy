package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

func (ap *apiConfig) handlerUserCreate(w http.ResponseWriter, r *http.Request) {

	type requestBody struct {
		Email string `json:"email"`
	}
	type responseBody struct {
		Id        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdateAt  time.Time `json:"updated_at"`
		Email     string    `json:"email"`
	}

	decoder := json.NewDecoder(r.Body)
	reqBody := requestBody{}
	if err := decoder.Decode(&reqBody); err != nil {
		respondWithError(w, http.StatusInternalServerError, "couldn't read create user request")
		return
	}

	user, err := ap.db.CreateUser(r.Context(), reqBody.Email)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			respondWithError(w, http.StatusConflict, "user already exists")
			return
		}

		respondWithError(w, http.StatusInternalServerError, "couldn't create user in database")
		return
	}

	respBody := responseBody{
		Id:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdateAt:  user.UpdatedAt,
		Email:     user.Email,
	}
	respondWithJSON(w, http.StatusCreated, respBody)
}
