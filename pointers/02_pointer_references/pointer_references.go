package main

import "strings"

func removeProfanity(message *string) {
	profanityMessages := [3]string{"fubb", "shiz", "witch"}

	for _, word := range profanityMessages {
		stars := strings.Repeat("*", len(word))
		*message = strings.ReplaceAll(*message, word, stars)
	}
}
