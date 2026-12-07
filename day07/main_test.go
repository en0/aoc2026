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
		{Name: "p1.given", Fn: part1, Input: testInput, Want: 140522445},
		{Name: "p2.given", Fn: part2, Input: testInput, Want: 0},
	})
}

func TestBetweenWayPoint(t *testing.T) {
	m := map[string]WayPoint{
		"C": DirectWayPoint{x: 10410, y: 13777},
		"F": DirectWayPoint{x: 9960, y: 13817},
		"SHOVEL": BetweenWayPoint{wA: "F", wB: "C"},
	}
	ans := m["SHOVEL"].Coords(m)
	if ans.X != 10185 || ans.Y != 13797 {
		t.Fatalf("got %v, want (10185, 13797)", ans)
	}
}
