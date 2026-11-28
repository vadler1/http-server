package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func (cfg *apiConfig) handlerValidateChirp(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}

	type responseSuccess struct {
		Valid bool `json:"valid"`
	}

	type responseError struct {
		Error string `json:"error"`
	}

	w.Header().Set("Content-Type", "application/json")

	decoder := json.NewDecoder(r.Body)
	encoder := json.NewEncoder(w)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		log.Printf("Error decoding parameters: %v", err)

		w.WriteHeader(http.StatusBadRequest)
		resp := responseError{Error: "Invalid request parameters"}
		encoder.Encode(resp)

		return
	}

	if len(params.Body) > 140 {
		w.WriteHeader(http.StatusBadRequest)
		resp := responseError{Error: "Chirp is too long"}
		encoder.Encode(resp)
		return
	}

	w.WriteHeader(http.StatusOK)
	resp := responseSuccess{Valid: true}
	encoder.Encode(resp)
}
