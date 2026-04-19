package stringsx

import (
	"reflect"
	"strings"
	"testing"
)

func TestReverseRunes(t *testing.T) {
	got := ReverseRunes("Go世界")
	want := "界世oG"
	if got != want {
		t.Fatalf("ReverseRunes = %q, want %q", got, want)
	}
}

func TestSplitAndTrim(t *testing.T) {
	got := SplitAndTrim(" go, lang, workbook ,,", ",")
	want := []string{"go", "lang", "workbook"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SplitAndTrim = %#v, want %#v", got, want)
	}
}

func FuzzSplitAndTrim(f *testing.F) {
	for _, seed := range []string{
		"go,lang",
		"  one, two , three ",
		",,,",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		parts := SplitAndTrim(input, ",")
		for _, part := range parts {
			if strings.TrimSpace(part) != part {
				t.Fatalf("part %q was not trimmed", part)
			}
		}
	})
}
