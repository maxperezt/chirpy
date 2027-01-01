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
		Password string `json:"password"`
		Email    string `json:"email"`
	}
	type requestResponse struct {
		User
		AccessToken  string `json:"token"`
		RefreshToken string `json:"refresh_token"`
	}

	var reqBody requestBody
	if err := parseRequestBody(r, &reqBody); err != nil {
		log.Println(err)
		respondWithError(w, http.StatusBadRequest, "couldn't read login request")
		return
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

	expiresIn, err := time.ParseDuration("1h")
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusBadRequest, "invalid duration")
		return
	}

	accessToken, err := auth.MakeJWT(user.ID, ac.signingSecret, expiresIn)
	if err != nil {
		log.Printf("%s: %v", errorUserLogin, err)
		respondWithError(w, http.StatusInternalServerError, errorUserLogin)
		return
	}

	refreshTokenDuration, _ := time.ParseDuration(fmt.Sprintf("%dh", 24*60))
	refreshToken, err := ac.db.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token:     auth.MakeRefreshToken(),
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(refreshTokenDuration),
	})
	if err != nil {
		log.Printf("%s: %v", errorUserLogin, err)
		respondWithError(w, http.StatusInternalServerError, errorUserLogin)
		return
	}

	respondWithJSON(w, http.StatusOK, requestResponse{
		ID:           user.ID,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
		Email:        user.Email,
		AccessToken:  accessToken,
		RefreshToken: refreshToken.Token,
	})
}
