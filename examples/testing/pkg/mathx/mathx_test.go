package mathx

import (
	"math"
	"testing"
)

func TestSum(t *testing.T) {
	testCases := []struct {
		name string
		nums []int
		want int
	}{
		{name: "empty", nums: nil, want: 0},
		{name: "single", nums: []int{7}, want: 7},
		{name: "many", nums: []int{1, 2, 3, 4}, want: 10},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			if got := Sum(tc.nums...); got != tc.want {
				t.Fatalf("Sum(%v) = %d, want %d", tc.nums, got, tc.want)
			}
		})
	}
}

func TestAverage(t *testing.T) {
	got, err := Average([]float64{10, 20, 30})
	if err != nil {
		t.Fatalf("Average returned error: %v", err)
	}

	if math.Abs(got-20) > 1e-9 {
		t.Fatalf("Average = %f, want 20", got)
	}
}

func TestAverageEmpty(t *testing.T) {
	_, err := Average(nil)
	if err == nil {
		t.Fatal("Average(nil) should return an error")
	}

	if err != ErrEmptyInput {
		t.Fatalf("Average(nil) error = %v, want %v", err, ErrEmptyInput)
	}
}

func BenchmarkFibonacci20(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = Fibonacci(20)
	}
}
