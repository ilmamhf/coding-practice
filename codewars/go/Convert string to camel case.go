package kata

import (
	"strings"
)

func ToCamelCase(s string) string {
	if s == "" {
		return s
	}
	res := ""
	upNext := false
	for _, char := range s {
		if string(char) == "-" || string(char) == "_" {
			upNext = true
		} else if upNext == true {
			res = res + strings.ToUpper(string(char))
			upNext = false
		} else {
			res = res + string(char)
		}
	}
	return res
}
