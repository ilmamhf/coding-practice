package kata

func Decode(roman string) int {
	romans := map[string]int{
		"I": 1,
		"V": 5,
		"X": 10,
		"L": 50,
		"C": 100,
		"D": 500,
		"M": 1000,
	}
	res := 0
	lastChar := 0
	for _, char := range roman {
		res += romans[string(char)]
		if lastChar != 0 && lastChar < romans[string(char)] {
			res -= lastChar * 2
		}
		lastChar = romans[string(char)]
	}
	return res
}
