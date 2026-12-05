package main

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/en0/aoc2026/internal/aoc"
	"github.com/en0/aoc2026/internal/aoc/ds"
)

//go:embed puzzle.txt
var input string

func parseInput(in string) ds.Grid {
	dat, err := aoc.ParseStrings(in, aoc.SplitLines(), aoc.FilterSpace())
	if err != nil {
		panic(err)
	}
	grid := ds.Grid{}
	for y, l := range dat {
		for x, c := range strings.Split(l, "") {
			if c == "#" {
				grid.AddPoint(ds.Point{X: x, Y: y})
			}
		}
	}
	return grid
}

func countSquaresP1(anchorIndex int, points []ds.Point, grid ds.Grid) int {
	ret := 0
	anchor := points[anchorIndex]
	for _, arm := range points[anchorIndex+1:] {
		if arm.Y == anchor.Y {
			d := arm.X - anchor.X
			p1 := ds.Point{X: anchor.X, Y: anchor.Y + d}
			p2 := ds.Point{X: arm.X, Y: arm.Y + d}
			if grid.HasPoint(p1) && grid.HasPoint(p2) {
				ret++
			}
		}
	}
	return ret
}

func part1(in string) int {
	ret := 0
	grid := parseInput(in)
	ordered := grid.SortedPoints()
	for i := range ordered {
		ret += countSquaresP1(i, ordered, grid)
	}
	return ret
}

func countSquaresP2(anchorIndex int, points []ds.Point, grid ds.Grid) int {
	ret := 0
	anchor := points[anchorIndex]
	for _, arm := range points[anchorIndex+1:] {
		if arm.X > anchor.X {
			dX, dY := arm.X-anchor.X, arm.Y-anchor.Y
			p1 := ds.Point{X: anchor.X - dY, Y: anchor.Y + dX}
			p2 := ds.Point{X: arm.X - dY, Y: arm.Y + dX}
			if grid.HasPoint(p1) && grid.HasPoint(p2) {
				ret++
			}
		}
	}
	return ret
}

func part2(in string) int {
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
