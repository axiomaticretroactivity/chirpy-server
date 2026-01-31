package main

import (
	"strings"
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
