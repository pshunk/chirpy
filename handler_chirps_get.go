package main

import (
	"net/http"
	"sort"

	"github.com/google/uuid"
	"github.com/pshunk/chirpy/internal/database"
)

type Chirps struct {
}

func (cfg *apiConfig) handlerGetChirps(w http.ResponseWriter, r *http.Request) {
	chirpArray := []Chirp{}
	var chirps []database.Chirp
	var err error

	authorId := r.URL.Query().Get("author_id")
	if authorId != "" {
		authorUuid, err := uuid.Parse(authorId)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Invalid author id", err)
			return
		}
		chirps, err = cfg.dbQueries.GetChirpsByAuthor(r.Context(), authorUuid)
	} else {
		chirps, err = cfg.dbQueries.GetChirps(r.Context())
	}
	if err != nil {
		respondWithError(w, 500, "Error getting chirps", err)
		return
	}
	for _, chirp := range chirps {
		chirpArray = append(chirpArray, Chirp{
			Id:        chirp.ID,
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
			Body:      chirp.Body,
			UserId:    chirp.UserID,
		})
	}
	sortQuery := r.URL.Query().Get("sort")
	if sortQuery == "desc" {
		sort.Slice(chirpArray, func(i, j int) bool {
			return chirpArray[i].CreatedAt.After(chirps[j].CreatedAt)
		})
	} else {
		sort.Slice(chirpArray, func(i, j int) bool {
			return chirpArray[i].CreatedAt.Before(chirps[j].CreatedAt)
		})
	}
	respondWithJSON(w, 200, chirpArray)
}

func (cfg *apiConfig) handlerGetChirp(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("chirpId"))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Invalid chirp id", err)
		return
	}
	chirp, err := cfg.dbQueries.GetChirpById(r.Context(), id)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Could not get chirp", err)
		return
	}
	respondWithJSON(w, 200, Chirp{
		Id:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserId:    chirp.UserID,
	})
}
