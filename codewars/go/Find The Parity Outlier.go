package kata

func FindOutlier(integers []int) int {
	lastOdd, lastEven, odd, even := 0, 0, 0, 0
	for i, num := range integers {
		if num%2 == 0 {
			lastEven = num
			even++
		}
		if num%2 != 0 {
			lastOdd = num
			odd++
		}
		if i > 1 {
			if odd == 1 {
				return lastOdd
			}
			if even == 1 {
				break
			}
		}
	}
	return lastEven
}
