package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
)

func (ap *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {

	type requestBody struct {
		Email string `json:"email"`
	}
	type responseBody struct {
		Id        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"creted_at"`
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
		log.Printf("bad request: %v", err)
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
