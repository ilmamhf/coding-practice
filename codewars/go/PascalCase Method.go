package kata

import (
	"strings"
	"unicode"
)

func CamelCase(s string) string {
	words := strings.Split(s, " ")
	for i, word := range words {
		if len(word) > 0 {
			r := []rune(word)
			r[0] = unicode.ToUpper(r[0])
			words[i] = string(r)
		}
	}
	return strings.Join(words, "")
}
