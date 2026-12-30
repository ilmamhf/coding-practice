package kata

import (
	"fmt"
	"strconv"
)

func Persistence(n int) int {
	num, sum, loop := n, 1, 0
	for {
		if num < 10 {
			break
		}
		str := strconv.Itoa(num)
		sum = int(str[0] - '0')
		fmt.Println(num, sum, str)
		for i := 1; i < len(str); i++ {
			sum *= int(str[i] - '0')
			fmt.Println(sum)
		}
		num = sum
		loop++
	}
	return loop
}
