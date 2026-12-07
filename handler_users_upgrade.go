package main

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/pshunk/chirpy/internal/auth"
)

func (cfg *apiConfig) handlerUpgradeUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Event string `json:"event"`
		Data  struct {
			UserId uuid.UUID `json:"user_id"`
		} `json:"data"`
	}

	key, err := auth.GetApiKey(r.Header)
	if key != cfg.polkaKey {
		respondWithError(w, 401, "Incorrect api key", nil)
		return
	}

	params := parameters{}
	decoder := json.NewDecoder(r.Body)
	err = decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters", err)
		return
	}

	if params.Event == "user.upgraded" {
		err = cfg.dbQueries.UpgradeUser(r.Context(), params.Data.UserId)
		if err != nil {
			respondWithError(w, http.StatusNotFound, "The user with that id does not exist", err)
			return
		}
	}

	w.WriteHeader(204)
}
