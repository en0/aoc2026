package main

import (
	_ "embed"
	"testing"

	"github.com/en0/aoc2026/internal/aoc"
	"github.com/en0/aoc2026/internal/aoctest"
)

//go:embed puzzle_test.txt
var testInput aoc.Input

func TestDay(t *testing.T) {
	aoctest.Run(t, []aoctest.TestCase{
		{Name: "p1.given", Fn: part1, Input: testInput, Want: 16},
		//{Name: "p2.given", Fn: part2, Input: testInput, Want: 0},
	})
}

func TestCheckInstr(t *testing.T) {
	tests := []struct{
		pat string
		instr string
		expected bool
	}{
		{"?ab", "ba", true},
		{"?ab", "ab", false},
		{"???", "a", true},
	}
	for _, tt := range tests {
		t.Run(tt.pat, func(t *testing.T) {
			if tt.expected != checkInstr(aoc.Input(tt.pat), tt.instr) {
				t.Fatalf("want %v, got %v",tt.expected, !tt.expected)
			}
		})
	}
}
