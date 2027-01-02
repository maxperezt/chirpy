package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/maxperezt/chirpy/internal/auth"
	"github.com/maxperezt/chirpy/internal/database"
)

type Chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

func (ac *apiConfig) handlerChirpCreate(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	type requestBody struct {
		Body string `json:"body"`
	}

	var reqBody requestBody
	if err := parseRequestBody(r, &reqBody); err != nil {
		respondWithError(w, http.StatusBadRequest, "couldn't read create chirp request")
	}

	tokenString, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusUnauthorized, "unauthorized user")
		return
	}

	userID, err := auth.ValidateJWT(tokenString, ac.signingSecret)
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusUnauthorized, "unauthorized user")
		return
	}

	if len(reqBody.Body) > 140 {
		respondWithError(w, http.StatusBadRequest, "Chirp is too long")
		return
	}

	chirp, err := ac.db.CreateChirp(
		r.Context(),
		database.CreateChirpParams{
			Body:   reqBody.Body,
			UserID: userID,
		})
	if err != nil {
		log.Printf("failed to create chirp: %v", err)
		respondWithError(w, http.StatusInternalServerError, "couldn't create chirp in the database")
		return
	}

	respondWithJSON(w, http.StatusCreated, Chirp{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdateAt,
		Body:      replaceBadWords(chirp.Body),
		UserID:    chirp.UserID,
	})

}

func replaceBadWords(text string) string {
	const censor = "****"
	badWords := map[string]string{"kerfuffle": censor, "sharbert": censor, "fornax": censor}

	words := strings.Split(text, " ")
	for i, word := range words {
		if _, ok := badWords[strings.ToLower(word)]; ok {
			words[i] = censor
		}
	}

	return strings.Join(words, " ")
}

func (ac *apiConfig) handlerChirpsRetrieve(w http.ResponseWriter, r *http.Request) {
	chirps, err := ac.db.GetChirps(r.Context())
	if err != nil {
		log.Printf("couldn't retrieve chirps from database: %v\n", err)
		respondWithError(w, http.StatusInternalServerError, "couldn't retrieve chirps")
		return
	}

	response := []Chirp{}
	for _, chirp := range chirps {
		response = append(response, Chirp{
			ID:        chirp.ID,
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdateAt,
			Body:      chirp.Body,
			UserID:    chirp.UserID,
		})
	}
	respondWithJSON(w, http.StatusOK, response)
}

func (ac *apiConfig) handlerChirpRetrieve(w http.ResponseWriter, r *http.Request) {
	chirpUUID, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid Chirp ID")
		return
	}

	chirpZero := database.Chirp{}
	chirp, err := ac.db.GetChirp(r.Context(), chirpUUID)
	if chirp == chirpZero {
		respondWithError(w, http.StatusNotFound, fmt.Sprintf("couldn't find chirp with id: %s", chirpUUID))
		return
	} else if err != nil {
		log.Printf("couldn't retrieve chirp from database: %v\n", err)
		respondWithError(w, http.StatusInternalServerError, "couldn't retrieve chirp")
		return
	}

	respondWithJSON(w, http.StatusOK, Chirp{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdateAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	})

}
func (ac *apiConfig) handlerChirpDelete(w http.ResponseWriter, r *http.Request) {
	chirpID, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid Chirp ID")
		return
	}

	tokenString, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusUnauthorized, "couldn't find access token")
		return
	}

	userID, err := auth.ValidateJWT(tokenString, ac.signingSecret)
	if err != nil {
		log.Println(err)
		respondWithError(w, http.StatusUnauthorized, "couldn't validate access token")
		return
	}

	chirp, err := ac.db.GetChirp(r.Context(), chirpID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "chirp not found")
		return
	}

	if chirp.UserID != userID {
		respondWithError(w, http.StatusForbidden, "user isn't the owner of this chirp")
		return
	}

	err = ac.db.DeleteChirp(r.Context(), chirpID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "couldn't delete chirp")
		return
	}

	respondWithJSON(w, http.StatusNoContent, nil)
}
