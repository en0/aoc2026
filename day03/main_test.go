package main

import (
	_ "embed"
	"testing"

	"github.com/en0/aoc2026/internal/aoc"
	"github.com/en0/aoc2026/internal/aoctest"
)

//go:embed puzzle_test00.txt
var testInput00 aoc.Input

//go:embed puzzle_test01.txt
var testInput01 aoc.Input

//go:embed puzzle_test02.txt
var testInput02 aoc.Input

//go:embed puzzle_test03.txt
var testInput03 aoc.Input

//go:embed puzzle_test04.txt
var testInput04 aoc.Input

//go:embed puzzle_test05.txt
var testInput05 aoc.Input

//go:embed puzzle_test06.txt
var testInput06 aoc.Input

//go:embed puzzle_test07.txt
var testInput07 aoc.Input

//go:embed puzzle_test08.txt
var testInput08 aoc.Input

//go:embed puzzle_test09.txt
var testInput09 aoc.Input

//go:embed puzzle_test10.txt
var testInput10 aoc.Input

//go:embed puzzle_test11.txt
var testInput11 aoc.Input

//go:embed puzzle_test12.txt
var testInput12 aoc.Input

//go:embed puzzle_test13.txt
var testInput13 aoc.Input

//go:embed puzzle_test14.txt
var testInput14 aoc.Input

//go:embed puzzle_test15.txt
var testInput15 aoc.Input

//go:embed puzzle_test16.txt
var testInput16 aoc.Input

func TestDay(t *testing.T) {
	aoctest.Run(t, []aoctest.TestCase{
		{Name: "p1.given-0", Fn: part1, Input: testInput00, Want: 1},
		{Name: "p1.given-1", Fn: part1, Input: testInput01, Want: 1},
		{Name: "p1.given-2", Fn: part1, Input: testInput02, Want: 1},
		{Name: "p1.given-3", Fn: part1, Input: testInput03, Want: 1},
		{Name: "p1.given-4", Fn: part1, Input: testInput04, Want: 2},
		{Name: "p1.given-5", Fn: part1, Input: testInput05, Want: 2},
		{Name: "p1.given-6", Fn: part1, Input: testInput06, Want: 2},
		{Name: "p1.given-7", Fn: part1, Input: testInput07, Want: 2},
		{Name: "p1.given-8", Fn: part1, Input: testInput08, Want: 5},
		{Name: "p1.given-9", Fn: part1, Input: testInput09, Want: 30},
		{Name: "p2.given-0", Fn: part2, Input: testInput00, Want: 1},
		{Name: "p2.given-1", Fn: part2, Input: testInput10, Want: 1},
		{Name: "p2.given-2", Fn: part2, Input: testInput11, Want: 1},
		{Name: "p2.given-3", Fn: part2, Input: testInput12, Want: 1},
		{Name: "p2.given-4", Fn: part2, Input: testInput13, Want: 6},
		{Name: "p2.given-5", Fn: part2, Input: testInput14, Want: 6},
		{Name: "p2.given-6", Fn: part2, Input: testInput15, Want: 5},
		{Name: "p2.given-7", Fn: part2, Input: testInput16, Want: 196},
	})
}
