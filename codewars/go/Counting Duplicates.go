package kata

import (
	"strings"
)

func duplicate_count(s1 string) int {
	record := make(map[string]int)
	res := 0
	for _, char := range s1 {
		char_normalized := strings.ToLower(string(char))
		_, ok := record[string(char_normalized)]
		if ok {
			record[string(char_normalized)]++
			if record[string(char_normalized)] == 2 {
				res++
			}
		} else {
			record[string(char_normalized)] = 1
		}
	}
	return res
}
