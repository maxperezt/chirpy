package main

import (
	"log"
	"net/http"

	"github.com/maxperezt/chirpy/internal/auth"
	"github.com/maxperezt/chirpy/internal/database"
)

func (ac *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	const errorUserLogin = "couldn't login user"

	type requestBody struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}

	var reqBody requestBody
	if err := parseRequestBody(r, &reqBody); err != nil {
		respondWithError(w, http.StatusBadRequest, "couldn't read login request")
	}

	user, err := ac.db.GetUserByEmail(r.Context(), reqBody.Email)
	if err != nil {
		var userZero database.User
		if user == userZero {
			respondWithError(w, http.StatusNotFound, "user doesn't exist")
			return
		}
		log.Printf("%s: %v", errorUserLogin, err)
		respondWithError(w, http.StatusInternalServerError, errorUserLogin)
		return
	}

	match, err := auth.CheckPasswordHash(reqBody.Password, user.HashedPassword)
	if err != nil {
		log.Printf("%s: %v", errorUserLogin, err)
		respondWithError(w, http.StatusInternalServerError, errorUserLogin)
		return
	} else if !match {
		respondWithError(w, http.StatusUnauthorized, "incorrect email or password")
		return
	}

	respondWithJSON(w, http.StatusOK, User{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
	})
}
