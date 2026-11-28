package main

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
)

func (cfg *apiConfig) handlerValidateChirp(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}

	type returnVals struct {
		CleanedBody string `json:"cleaned_body"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters", err)

		return
	}

	if len(params.Body) > 140 {
		respondWithError(w, http.StatusBadRequest, "Chirp is too long", nil)
		return
	}

	respondWithJSON(w, http.StatusOK, returnVals{
		CleanedBody: sanitizeChirp(params.Body),
	})
}

func sanitizeChirp(body string) string {
	words := strings.Split(body, " ")

	sanitized := []string{}
	for _, word := range words {
		if regexp.MustCompile(`(?i)^(kerfuffle|sharbert|fornax)$`).MatchString(word) {
			word = "****"
		}
		sanitized = append(sanitized, word)
	}

	return strings.Join(sanitized, " ")
}
