package kata

func FindEvenIndex(arr []int) int {
	var left, right int
	for i := 0; i < len(arr); i++ {
		if i != 0 {
			for j := 0; j < i; j++ {
				left = left + arr[j]
			}
		}
		if i != len(arr)-1 {
			for k := i + 1; k < len(arr); k++ {
				right = right + arr[k]
			}
		}
		if left == right {
			return i
		}
		left, right = 0, 0
	}
	return -1
}
