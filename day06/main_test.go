package main

import (
	_ "embed"
	"testing"

	"github.com/en0/aoc2026/internal/aoc/ds"
	"github.com/en0/aoc2026/internal/aoctest"
)

//go:embed puzzle_test.txt
var testInput string

func TestDay(t *testing.T) {
	aoctest.Run(t, []aoctest.TestCase{
		{Name: "p1.given", Fn: part1, Input: testInput, Want: 6},
		{Name: "p2.given", Fn: part2, Input: testInput, Want: 264},
	})
}

func TestOrientGrid(t *testing.T) {
	grid := ds.Matrix[int]{}
	grid.Set(ds.Vec2{X: 0, Y: 0}, 4)
	grid.Set(ds.Vec2{X: 1, Y: 0}, 9)
	grid.Set(ds.Vec2{X: 2, Y: 0}, 2)
	grid.Set(ds.Vec2{X: 0, Y: 1}, 1)
	grid.Set(ds.Vec2{X: 1, Y: 1}, 6)
	grid.Set(ds.Vec2{X: 2, Y: 1}, 5)
	grid.Set(ds.Vec2{X: 0, Y: 2}, 3)
	grid.Set(ds.Vec2{X: 1, Y: 2}, 8)
	grid.Set(ds.Vec2{X: 2, Y: 2}, 7)
	newGrid := orientGrid(grid, map[ds.Vec2]int{
		{X: 11, Y: 20}: 1,
		{X: 10, Y: 22}: 2,
		{X: 12, Y: 20}: 3,
	})
	v, found := newGrid.Get(ds.Vec2{X: 12, Y: 22})
	if !found {
		t.Fatalf("cell not found")
	}
	if v != 7 {
		t.Fatalf("got %d, want 7", v)
	}
}

