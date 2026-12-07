package main

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/pshunk/chirpy/internal/auth"
)

func (cfg *apiConfig) handlerDeleteChirp(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't find JWT", err)
		return
	}
	userId, err := auth.ValidateJWT(token, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't validate JWT", err)
		return
	}

	chirpId, err := uuid.Parse(r.PathValue("chirpId"))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Invalid chirp id", err)
		return
	}
	chirp, err := cfg.dbQueries.GetChirpById(r.Context(), chirpId)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Could not get chirp", err)
		return
	}

	if userId != chirp.UserID {
		respondWithError(w, http.StatusForbidden, "Chirps can only be deleted by the author", nil)
		return
	}

	err = cfg.dbQueries.DeleteChirpById(r.Context(), chirpId)
	if err != nil {
		respondWithError(w, 500, "Error deleting chirp", err)
		return
	}

	w.WriteHeader(204)
	w.Write([]byte("Chirp deleted successfully"))
}
