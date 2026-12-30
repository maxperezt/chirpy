package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

func handlerValidateChirp(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	type requestBody struct {
		Body string `json:"body"`
	}
	type responseBody struct {
		CleanedBody string `json:"cleaned_body"`
	}

	data, err := io.ReadAll(r.Body)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}

	reqBody := requestBody{}
	if err := json.Unmarshal(data, &reqBody); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}

	if len(reqBody.Body) > 140 {
		respondWithError(w, http.StatusBadRequest, "Chirp is too long")
		return
	}

	respondWithJSON(w, http.StatusOK, responseBody{
		CleanedBody: replaceBadWords(reqBody.Body),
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
