package kata

import (
	"strings"
)

func DuplicateEncode(word string) string {
	word = strings.ToLower(word)
	newWord := ""
	record := make(map[rune]int)
	for _, char := range word {
		if _, ok := record[char]; ok {
			record[char]++
		} else {
			record[char] = 1
		}
	}
	for _, char := range word {
		if record[char] > 1 {
			newWord += ")"
		} else {
			newWord += "("
		}
	}
	return newWord
}
