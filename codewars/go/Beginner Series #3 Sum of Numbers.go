package kata

func GetSum(a, b int) int {
	if a == b {
		return a
	}
	if a > b {
		a, b = b, a
	}
	res := 0
	for i := a; i <= b; i++ {
		res = res + i
	}
	return res
}
