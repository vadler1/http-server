package main

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/vadler1/http-server/internal/auth"
	"github.com/vadler1/http-server/internal/database"
)

type JsonChirp struct {
	ID        string `json:"id"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	Body      string `json:"body"`
	UserID    string `json:"user_id"`
}

func dbChirpToJSON(chirp database.Chirp) JsonChirp {
	return JsonChirp{
		ID:        chirp.ID.String(),
		CreatedAt: chirp.CreatedAt.String(),
		UpdatedAt: chirp.UpdatedAt.String(),
		Body:      chirp.Body,
		UserID:    chirp.UserID.String(),
	}
}

func (cfg *apiConfig) handlerCreateChirp(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body   string `json:"body"`
		UserID string `json:"user_id"`
	}

	bearerToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Failed to get bearer token", err)
		return
	}

	userID, err := auth.ValidateJWT(bearerToken, cfg.authSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Failed to parse token", err)
		return
	}

	params, err := parseJson[parameters](r.Body)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// userID, err := uuid.Parse(params.UserID)
	// if err != nil {
	// 	respondWithError(w, http.StatusBadRequest, "Failed to parse user ID", err)
	// 	return
	// }

	user, err := cfg.dbQueries.GetUserByID(r.Context(), uuid.UUID(userID))
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get user", err)
		return
	}

	chirp, err := cfg.dbQueries.CreateChirp(r.Context(), database.CreateChirpParams{
		Body:   params.Body,
		UserID: user.ID,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create chirp", err)
		return
	}

	respondWithJSON(w, http.StatusCreated, dbChirpToJSON(chirp))
}

func (cfg *apiConfig) handlerGetChirps(w http.ResponseWriter, r *http.Request) {
	chirps, err := cfg.dbQueries.GetChirps(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get chirps", err)
		return
	}

	jsonChirps := make([]JsonChirp, len(chirps))
	for i, chirp := range chirps {
		jsonChirps[i] = dbChirpToJSON(chirp)
	}

	respondWithJSON(w, http.StatusOK, jsonChirps)
}

func (cfg *apiConfig) handlerGetChirp(w http.ResponseWriter, r *http.Request) {
	chirpIDStr := r.PathValue("chirpID")
	chirpID, err := uuid.Parse(chirpIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Failed to parse chirp ID", err)
		return
	}

	chirp, err := cfg.dbQueries.GetChirpByID(r.Context(), chirpID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Chirp not found", err)
		return
	}

	respondWithJSON(w, http.StatusOK, dbChirpToJSON(chirp))
}
