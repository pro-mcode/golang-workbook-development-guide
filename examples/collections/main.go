package main

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

func wordFrequencies(words []string) map[string]int {
	counts := make(map[string]int, len(words))
	for _, word := range words {
		normalized := strings.ToLower(strings.TrimSpace(word))
		if normalized == "" {
			continue
		}
		counts[normalized]++
	}
	return counts
}

func main() {
	array := [3]string{"Ada", "Linus", "Ken"}
	fmt.Println("array:", array)

	scores := []int{42, 9, 15}
	scores = append(scores, 23)
	fmt.Println("slice:", scores, "len:", len(scores), "cap:", cap(scores))

	sorted := slices.Clone(scores)
	slices.Sort(sorted)
	fmt.Println("sorted clone:", sorted)

	counts := wordFrequencies([]string{"Go", "go", "gopher", " Go ", "workbook"})
	fmt.Println("map:", counts)

	phrase := "Go gopher 世界"
	fmt.Printf("phrase=%q bytes=%d runes=%d\n", phrase, len(phrase), utf8.RuneCountInString(phrase))

	for i, r := range phrase {
		fmt.Printf("byte=%d rune=%q\n", i, r)
	}
}
