package engine

import (
	"strings"
	"unicode"
)

func Tokenize(text string) []string {
	// log.Println("Tokenizing text:", text)
	lower := strings.ToLower(text)

	// Splits the string whenever a character is NOT a letter or a digit
	return strings.FieldsFunc(lower, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}
