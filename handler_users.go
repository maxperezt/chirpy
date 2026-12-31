package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/maxperezt/chirpy/internal/auth"
	"github.com/maxperezt/chirpy/internal/database"
)

func (ap *apiConfig) handlerUserCreate(w http.ResponseWriter, r *http.Request) {
	const errorCreateUser = "couldn't create user"

	type requestBody struct {
		Email    string `json:"email"`
		Password string `json:"password"`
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
		respondWithError(w, http.StatusInternalServerError, "couldn't read user request")
		return
	}

	passwordHash, err := auth.HashPassword(reqBody.Password)
	if err != nil {
		log.Printf("%s: %v", errorCreateUser, err)
		respondWithError(w, http.StatusInternalServerError, errorCreateUser)
		return
	}

	user, err := ap.db.CreateUser(r.Context(), database.CreateUserParams{
		Email:          reqBody.Email,
		HashedPassword: passwordHash,
	})
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			respondWithError(w, http.StatusConflict, "user already exists")
			return
		}

		respondWithError(w, http.StatusInternalServerError, errorCreateUser)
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
