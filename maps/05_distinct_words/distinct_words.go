package main

import "strings"

func countDistinctWords(messages []string) int {
	totalDistinctWords := make(map[string]bool)

	for _, message := range messages {
		for _, word := range strings.Fields(message) {
			totalDistinctWords[strings.ToLower(word)] = true
		}
	}

	return len(totalDistinctWords)
}
