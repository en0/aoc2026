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

func parseInput(in string) ds.Matrix[struct{}] {
	dat, err := aoc.ParseStrings(in, aoc.SplitLines(), aoc.FilterSpace())
	if err != nil {
		panic(err)
	}
	grid := ds.Matrix[struct{}]{}
	for y, l := range dat {
		for x, c := range strings.Split(l, "") {
			if c == "#" {
				grid.Set(ds.Vec2{X: x, Y: y}, struct{}{})
			}
		}
	}
	return grid
}

func countSquaresP1(anchorIndex int, vec []ds.Vec2, grid ds.Matrix[struct{}]) int {
	ret := 0
	anchor := vec[anchorIndex]
	for _, arm := range vec[anchorIndex+1:] {
		if arm.Y == anchor.Y {
			d := arm.X - anchor.X
			p1 := ds.Vec2{X: anchor.X, Y: anchor.Y + d}
			p2 := ds.Vec2{X: arm.X, Y: arm.Y + d}
			if grid.HasKey(p1) && grid.HasKey(p2) {
				ret++
			}
		}
	}
	return ret
}

func part1(in string) int {
	ret := 0
	grid := parseInput(in)
	ordered := grid.Keys()
	for i := range ordered {
		ret += countSquaresP1(i, ordered, grid)
	}
	return ret
}

func countSquaresP2(anchorIndex int, vec []ds.Vec2, grid ds.Matrix[struct{}]) int {
	ret := 0
	anchor := vec[anchorIndex]
	for _, arm := range vec[anchorIndex+1:] {
		if arm.X > anchor.X {
			dX, dY := arm.X-anchor.X, arm.Y-anchor.Y
			p1 := ds.Vec2{X: anchor.X - dY, Y: anchor.Y + dX}
			p2 := ds.Vec2{X: arm.X - dY, Y: arm.Y + dX}
			if grid.HasKey(p1) && grid.HasKey(p2) {
				ret++
			}
		}
	}
	return ret
}

func part2(in string) int {
	ret := 0
	grid := parseInput(in)
	ordered := grid.Keys()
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
