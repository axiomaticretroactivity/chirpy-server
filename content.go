package main

import (
	"strings"
)

type createdUser struct {
	ID        string `json:"id"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	Email     string `json:"email"`
}

type createdChirp struct {
	ID        string `json:"id"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	Body      string `json:"body"`
	UserID    string `json:"user_id"`
}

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
