package main

import (
	_ "embed"
	"fmt"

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

func countSquaresP1(anchorIndex int, points []aoc.Point, grid aoc.Grid) int {
	ret := 0
	anchor := points[anchorIndex]
	for _,arm := range points[anchorIndex+1:] {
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
	ordered := grid.SortedPoints()
	for i := range ordered {
		ret += countSquaresP1(i, ordered, grid)
	}
	return ret
}

func countSquaresP2(anchorIndex int, points []aoc.Point, grid aoc.Grid) int {
	ret := 0
	anchor := points[anchorIndex]
	for _, arm := range points[anchorIndex+1:] {
		if arm.X > anchor.X {
			dX, dY := arm.X - anchor.X, arm.Y - anchor.Y
			p1 := aoc.Point{X: anchor.X - dY, Y: anchor.Y + dX}
			p2 := aoc.Point{X: arm.X - dY, Y: arm.Y + dX}
			if grid.HasPoint(p1) && grid.HasPoint(p2) {
				ret++
			}
		}
	}
	return ret
}

func part2(in aoc.Input) int {
	ret := 0
	grid := parseInput(in)
	ordered := grid.SortedPoints()
	for i := range ordered {
		ret += countSquaresP2(i, ordered, grid)
	}
	return ret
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
