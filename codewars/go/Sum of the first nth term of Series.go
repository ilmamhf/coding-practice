package kata

import (
	"fmt"
)

func SeriesSum(n int) string {
	var sum float64
	var denominator float64 = 1
	for i := 0; i < n; i++ {
		sum = sum + 1/denominator
		denominator = denominator + 3
	}
	return fmt.Sprintf("%.2f", sum)
}
