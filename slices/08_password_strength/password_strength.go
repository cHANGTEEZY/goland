package main

import (
	"unicode"
)

func CheckIsSpecialChar(char rune) bool {
	return !unicode.IsLetter(char) && !unicode.IsDigit(char)
}

func CheckIsUpperChar(char rune) bool {
	return char >= 'A' && char <= 'Z'
}

func CheckIsNumber(char rune) bool {
	return unicode.IsDigit(char)
}

func isValidPassword(password string) bool {
	maxLength := 12
	minLength := 5

	if len(password) > maxLength || len(password) < minLength {
		return false
	}

	hasUpperCase := false
	hasSpecialChar := false
	hasNumber := false

	for _, char := range password {
		if CheckIsSpecialChar(char) {
			hasSpecialChar = true
		}

		if CheckIsNumber(char) {
			hasNumber = true
		}

		if CheckIsUpperChar(char) {
			hasUpperCase = true
		}
	}

	return hasUpperCase && !hasSpecialChar && hasNumber
}
