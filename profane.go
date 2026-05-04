package main

import "strings"

var profaneWords = []string{"kerfuffle", "sharbert", "fornax"}

func clean(text string) string {
	words := strings.Split(text, " ")
	for i, word := range words {
		lowerWord := strings.ToLower(word)
		
		for _, profaneWord := range profaneWords {
			if lowerWord == profaneWord {
				words[i] = "****"
			}
		}
	}

	return strings.Join(words, " ")
}
