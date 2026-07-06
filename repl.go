package main

import (
	"strings"
)

// cleanInput lowercases the input string and splits it into a slice of words by whitespace.
func cleanInput(text string) []string {
	lowercased := strings.ToLower(text)
	words := strings.Fields(lowercased)
	return words
}
