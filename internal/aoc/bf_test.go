package aoc

import (
	"slices"
	"testing"
)

func TestGenSeq(t *testing.T) {
	tests := []struct{
		chars string
		lim int
		expect []string
	}{
		{ "a", 1, []string{"a"} },
		{ "a", 2, []string{"a", "aa"} },
		{ "a", 3, []string{"a", "aa", "aaa"} },
		{ "ab", 2, []string{"a", "b", "aa", "ab", "ba", "bb"} },
		{ "ab", 3, []string{
			"a", "b",
			"aa", "ab", "ba", "bb",
			"aaa", "aab", "aba", "abb", "baa", "bab", "bba", "bbb",
		} },
	}
	for _, tt := range tests {
		t.Run(tt.chars, func(t *testing.T) {
			actual := slices.Collect(GenSeq(tt.chars, tt.lim))
			if !slices.Equal(actual, tt.expect) {
				t.Fatalf("want %v, got %v", tt.expect, actual)
			}
		})
	}
}
