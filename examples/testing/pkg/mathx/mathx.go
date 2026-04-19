package mathx

import "errors"

var ErrEmptyInput = errors.New("empty input")

func Sum(nums ...int) int {
	total := 0
	for _, num := range nums {
		total += num
	}
	return total
}

func Average(nums []float64) (float64, error) {
	if len(nums) == 0 {
		return 0, ErrEmptyInput
	}

	var total float64
	for _, num := range nums {
		total += num
	}

	return total / float64(len(nums)), nil
}

func Fibonacci(n int) int {
	if n < 0 {
		panic("negative fibonacci input")
	}

	if n < 2 {
		return n
	}

	a, b := 0, 1
	for i := 2; i <= n; i++ {
		a, b = b, a+b
	}

	return b
}
