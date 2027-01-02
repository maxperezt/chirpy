package main

import (
	"log"
	"net/http"
	"strings"

	"github.com/maxperezt/chirpy/internal/auth"
	"github.com/maxperezt/chirpy/internal/database"
)

func (ac *apiConfig) handlerUserCreate(w http.ResponseWriter, r *http.Request) {
	const errorCreateUser = "couldn't create user"

	type requestBody struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var reqBody requestBody
	if err := parseRequestBody(r, &reqBody); err != nil {
		respondWithError(w, http.StatusBadRequest, "couldn't read create user request")
	}

	passwordHash, err := auth.HashPassword(reqBody.Password)
	if err != nil {
		log.Printf("%s: %v", errorCreateUser, err)
		respondWithError(w, http.StatusInternalServerError, errorCreateUser)
		return
	}

	user, err := ac.db.CreateUser(r.Context(), database.CreateUserParams{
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

	respBody := User{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
	}
	respondWithJSON(w, http.StatusCreated, respBody)
}

func (ac *apiConfig) handlerUserUpdate(w http.ResponseWriter, r *http.Request) {
	const errorUpdateUser = "couldn't update user"

	type requestBody struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var reqBody requestBody
	if err := parseRequestBody(r, &reqBody); err != nil {
		respondWithError(w, http.StatusBadRequest, "couldn't read update user request")
		return
	}

	hashedPassword, err := auth.HashPassword(reqBody.Password)
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, errorUpdateUser)
		return
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusUnauthorized, "couldn't retrieve access token")
		return
	}
	userID, err := auth.ValidateJWT(token, ac.signingSecret)
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusUnauthorized, "invalid token")
		return
	}

	user, err := ac.db.UpdateUser(r.Context(), database.UpdateUserParams{
		ID:             userID,
		Email:          reqBody.Email,
		HashedPassword: hashedPassword,
	})
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusInternalServerError, errorUpdateUser)
		return
	}

	respondWithJSON(w, http.StatusOK, createUserFromDB(user))
}
