package main

import (
	_ "embed"
	"testing"

	"github.com/en0/aoc2026/internal/aoctest"
)

//go:embed puzzle_test.txt
var testInput string

func TestDay(t *testing.T) {
	aoctest.Run(t, []aoctest.TestCase{
		{Name: "p1.given", Fn: part1, Input: testInput, Want: 4268},
		{Name: "p2.given", Fn: part2, Input: testInput, Want: 35332647},
	})
}

func TestButtons(t *testing.T) {
	for _, tt := range []struct{
		name string
		button Button
		value int
		expect int
	}{
		{"[3](0)", btnAppend(3), 0, 3},
		{"[3](3)", btnAppend(3), 3, 33},
		{"[*3](0)", btnMultiply(11), 0, 0},
		{"[*11](123)", btnMultiply(11), 123, 1353},
		{"[/7](0)", btnDivide(7), 0, 0},
		{"[/7](0)", btnDivide(7), 0, 0},
		{"[/7](118)", btnDivide(7), 118, 16},
		{"[/7](16)", btnDivide(7), 16, 2},
		{"[1->8](101)", btnReplace(1, 8), 101, 808},
		{"[0->8](0)", btnReplace(0, 8), 0, 8},
		{"[oct](123)", btnOctal(), 123, 173},
		{"[oct](173)", btnOctal(), 173, 255},
		{"[bksp](26)", btnDivide(10), 26, 2},
		{"[bksp](2)", btnDivide(10), 2, 0},
		{"[bksp](0)", btnDivide(10), 0, 0},
	}{
		t.Run(tt.name, func(t *testing.T) {
			if actual := tt.button(tt.value); actual != tt.expect {
				t.Fatalf("want %v, got %v", tt.expect, actual)
			}
		})
	}
}
