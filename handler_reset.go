package main

import (
	"net/http"
)

const PLATFORM_DEV = "dev"

func (cfg *apiConfig) handlerReset(w http.ResponseWriter, r *http.Request) {
	if cfg.platform != PLATFORM_DEV {
		respondWithError(w, http.StatusForbidden, "Reset not allowed", nil)
		return
	}

	// Reset chirps in the database
	err := cfg.dbQueries.DeleteChirps(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to reset chirps", err)
		return
	}

	// Reset users in the database
	err = cfg.dbQueries.DeleteUsers(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to reset users", err)
		return
	}

	// reset fileserver hits
	cfg.fileserverHits.Store(0)

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Reset successful",
	})
}
