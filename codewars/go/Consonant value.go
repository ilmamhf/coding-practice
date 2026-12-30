package kata

func solve(str string) int {
	highest, curr := 0, 0
	for _, char := range str {
		num := char - 'a' + 1
		if num != 1 && num != 5 && num != 9 && num != 15 && num != 21 {
			curr += int(num)
		} else {
			curr = 0
		}
		if curr > highest {
			highest = curr
		}
	}
	return highest
}
