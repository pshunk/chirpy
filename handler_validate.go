package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

const maxChirpLength = 140
const profanityReplacementString = "****"

func handlerValidate(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}
	type returnValues struct {
		CleanedBody string `json:"cleaned_body"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters", err)
		return
	}
	if len(params.Body) > maxChirpLength {
		respondWithError(w, http.StatusBadRequest, "Chirp is too long", nil)
		return
	}
	disallowedWords := []string{"kerfuffle", "sharbert", "fornax"}
	words := strings.Split(params.Body, " ")
	for i, word := range words {
		for _, dWord := range disallowedWords {
			if strings.ToLower(word) == dWord {
				words[i] = profanityReplacementString
			}
		}
	}
	cleanedText := strings.Join(words, " ")
	respondWithJSON(w, http.StatusOK, returnValues{
		CleanedBody: cleanedText,
	})
}
