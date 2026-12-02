package main

import (
	"net/http"
	"time"
	"uuid"

	"github.com/vadler1/http-server/internal/auth"
	"github.com/vadler1/http-server/internal/database"
)

type JsonUser struct {
	ID        string  `json:"id"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
	Email     string  `json:"email"`
	Token     *string `json:"token,omitempty"`
}

func dbUserToJSON(user database.User, token *string) JsonUser {
	return JsonUser{
		ID:        user.ID.String(),
		CreatedAt: user.CreatedAt.String(),
		UpdatedAt: user.UpdatedAt.String(),
		Email:     user.Email,
		Token:     token,
	}
}

func (cfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	params, err := parseJson[parameters](r.Body)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to decode parameters", err)
		return
	}

	if params.Password == "" {
		respondWithError(w, http.StatusBadRequest, "Password is required", nil)
		return
	}
	if params.Email == "" {
		respondWithError(w, http.StatusBadRequest, "Email is required", nil)
		return
	}

	hashedPassword, err := auth.HashPassword(params.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to hash password", err)
		return
	}

	user, err := cfg.dbQueries.CreateUser(r.Context(), database.CreateUserParams{
		Email:          params.Email,
		HashedPassword: hashedPassword,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create user", err)
		return
	}

	respondWithJSON(w, http.StatusCreated, dbUserToJSON(user, nil))
}

func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email            string `json:"email"`
		Password         string `json:"password"`
		ExpiresInSeconds *int   `json:"expires_in_seconds"`
	}

	params, err := parseJson[parameters](r.Body)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to decode parameters", err)
		return
	}

	if params.Password == "" {
		respondWithError(w, http.StatusBadRequest, "Password is required", nil)
		return
	}
	if params.Email == "" {
		respondWithError(w, http.StatusBadRequest, "Email is required", nil)
		return
	}

	var expiresInSeconds int
	if params.ExpiresInSeconds != nil {
		expiresInSeconds = *params.ExpiresInSeconds
	} else {
		expiresInSeconds = 3600 // default to 1 hour
	}

	if expiresInSeconds <= 0 {
		respondWithError(w, http.StatusBadRequest, "ExpiresInSeconds must be positive", nil)
		return
	} else if expiresInSeconds > 3600 {
		// hardcap to 1 hour
		expiresInSeconds = 3600
	}

	user, err := cfg.dbQueries.GetUserByEmail(r.Context(), params.Email)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	match, err := auth.CheckPasswordHash(params.Password, user.HashedPassword)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", err)
		return
	}
	if !match {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized", nil)
		return
	}

	token, err := auth.MakeJWT(uuid.UUID(user.ID), cfg.authSecret, time.Duration(expiresInSeconds)*time.Second)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create JWT", err)
		return
	}

	respondWithJSON(w, http.StatusOK, dbUserToJSON(user, &token))
}
