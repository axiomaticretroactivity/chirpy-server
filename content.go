package main

import (
	"strings"

	"github.com/axiomaticretroactivity/chirpy-server/internal/database"
)

var profanity = []string{"kerfuffle", "sharbert", "fornax"}

func replaceContent(input, replacement string, toReplace []string) string {
	words := strings.Split(input, " ")
	for i, word := range words {
		for _, wordToReplace := range toReplace {
			if strings.ToLower(word) == wordToReplace {
				words[i] = replacement
			}
		}
	}

	return strings.Join(words, " ")
}

func isEmail(input string) bool {
	if len(input) == 0 {
		return false
	}

	containsAtSymbol := strings.ContainsRune(input, '@')
	containsPeriod := strings.ContainsRune(input, '.')
	if containsAtSymbol && containsPeriod {
		return true
	}
	return false
}

func formatChirp(chirp database.Chirp) chirpResponse {
	return chirpResponse{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID.String(),
	}
}
