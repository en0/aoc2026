package main

import (
	"cmp"
	_ "embed"
	"fmt"
	"maps"
	"slices"

	"github.com/en0/aoc2026/internal/aoc"
	"github.com/en0/aoc2026/internal/aoc/seq"
)

//go:embed puzzle.txt
var input string

func toCatalog(in string) map[int]int {
	dat, err := aoc.ParseInts(in, aoc.SplitLines(), aoc.FilterSpace())
	if err != nil {
		panic(err)
	}
	cat := make(map[int]int)
	for _, l := range dat {
		cat[l]++
	}
	return cat
}

func reduceTop3(items []int) int {
	return seq.Reduce(items[:3], 1, func(ax, bx int) int { return ax * bx })
}

func part1(in string) int {
	cat := toCatalog(in)
	return reduceTop3(slices.SortedFunc(maps.Keys(cat), func(a, b int) int {
		return cmp.Compare(cat[b], cat[a])
	}))
}

func part2(in string) int {
	cat := toCatalog(in)
	return reduceTop3(slices.SortedFunc(maps.Keys(cat), func(a, b int) int {
		return cmp.Compare(cat[a], cat[b])
	}))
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
