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
		//{Name: "p2.given", Fn: part2, Input: testInput, Want: 16},
		//{Name: "p2.given", Fn: part2, Input: aoc.Input("gbr??y??gbr"), Want: 8},
	})
}
