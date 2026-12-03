package main

import (
	_ "embed"
	"fmt"
	"slices"

	"github.com/en0/aoc2026/internal/aoc"
)

//go:embed puzzle.txt
var input aoc.Input

func parseInput(in aoc.Input) aoc.Grid {
	grid := aoc.Grid{}
	for y, l := range in.Lines() {
		for x, c := range l.AsRuneArray() {
			if c == '#' {
				grid.AddPoint(aoc.Point{X: x, Y: y})
			}
		}
	}
	return grid
}

func countSquares(anchor aoc.Point, grid aoc.Grid) int {
	ret := 0
	points := grid.SortedPoints()
	anchor_index := slices.Index(points, anchor)
	if anchor_index == -1 { return 0 }
	for _,arm := range points[anchor_index+1:] {
		if arm.Y == anchor.Y {
			d := arm.X - anchor.X
			p1 := aoc.Point{X: anchor.X, Y: anchor.Y + d}
			p2 := aoc.Point{X: arm.X, Y: arm.Y + d}
			if grid.HasPoint(p1) && grid.HasPoint(p2) {
				ret++
			}
		}
	}
	return ret
}

func part1(in aoc.Input) int {
	ret := 0
	grid := parseInput(in)
	for _, p := range grid.Points() {
		ret += countSquares(p, grid)
	}
	return ret
}

func part2(in aoc.Input) int {
	return 0
}

func main() {
	var result int
	fmt.Println("\nPart 1 ------")
	result = part1(input)
	fmt.Println("  Result:", result)

	fmt.Println("\nPart 2 ------")
	result = part2(input)
	fmt.Println("  Result:", result)
}
