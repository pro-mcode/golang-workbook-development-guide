package main

import "fmt"

const secondsPerMinute = 60

func divide(a, b int) (int, int) {
	return a / b, a % b
}

func classify(score int) string {
	switch {
	case score >= 70:
		return "pass"
	case score >= 50:
		return "review"
	default:
		return "needs more work"
	}
}

func main() {
	defer fmt.Println("defer executes at the end of main")

	name := "Gopher"
	var studyDay int = 1
	isLearning := true

	quotient, remainder := divide(17, 5)

	fmt.Printf("name=%s day=%d learning=%t\n", name, studyDay, isLearning)
	fmt.Printf("17 / 5 = %d remainder %d\n", quotient, remainder)
	fmt.Printf("seconds per minute: %d\n", secondsPerMinute)

	if isLearning && studyDay > 0 {
		fmt.Println("Small daily practice compounds quickly.")
	}

	for i := 1; i <= 3; i++ {
		fmt.Printf("loop iteration %d\n", i)
	}

	switch mood := classify(87); mood {
	case "pass":
		fmt.Println("classification: keep going")
	case "review":
		fmt.Println("classification: revisit the chapter")
	default:
		fmt.Println("classification: slow down and practice")
	}
}
