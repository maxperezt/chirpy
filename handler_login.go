package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/maxperezt/chirpy/internal/auth"
	"github.com/maxperezt/chirpy/internal/database"
)

func (ac *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	const errorUserLogin = "couldn't login user"

	type requestBody struct {
		Password         string `json:"password"`
		Email            string `json:"email"`
		ExpiresInSeconds int    `json:"expires_in_seconds"`
	}
	type requestResponse struct {
		User
		Token string `json:"token"`
	}

	var reqBody requestBody
	if err := parseRequestBody(r, &reqBody); err != nil {
		log.Println(err)
		respondWithError(w, http.StatusBadRequest, "couldn't read login request")
		return
	}

	if reqBody.ExpiresInSeconds == 0 {
		reqBody.ExpiresInSeconds = 216000 // 1 hour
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

	expiresIn, err := time.ParseDuration(fmt.Sprintf("%ds", reqBody.ExpiresInSeconds))
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusBadRequest, "invalid duration")
		return
	}

	tokenString, err := auth.MakeJWT(user.ID, ac.signingSecret, expiresIn)
	if err != nil {
		log.Printf("%s: %v", errorUserLogin, err)
		respondWithError(w, http.StatusInternalServerError, errorUserLogin)
		return
	}

	respondWithJSON(w, http.StatusOK, requestResponse{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
		Token:     tokenString,
	})
}
