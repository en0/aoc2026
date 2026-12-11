package main

import (
	_ "embed"
	"fmt"

	"github.com/en0/aoc2026/internal/aoc"
	"github.com/en0/aoc2026/internal/aoc/utils"
)

//go:embed puzzle.txt
var input string

func checkRows(rows []string) bool {
	if len(rows) == 0 {
		return false
	}
	for i := range len(rows[0]) {
		c := byte('?')
		for _, r := range rows {
			if c == '?' {
				if r[i] != '?' {
					c = r[i]
				}
			} else {
				if r[i] != '?' && r[i] != c {
					return false
				}
			}
		}
	}
	return true
}

func stackAttack(bc string, c int) bool {
	var rows []string
	for len(bc) > c {
		rows = append(rows, bc[:c])
		bc = bc[c:]
	}
	if len(bc) > 0 {
		for len(bc) < c {
			bc = bc + "?"
		}
		rows = append(rows, bc)
	}
	return checkRows(rows)
}

func findMinimalInstructions(code string) int {
	for i := range len(code) {
		if stackAttack(code, i+1) {
			return i+1
		}
	}
	return 0
}

func part1(in string) int {
	var ret int
	dat := utils.Yolo(aoc.ParseStrings(in, aoc.SplitLnTrimAndFilter()...))
	for _, d := range dat {
		ret += findMinimalInstructions(d)
	}
	return ret
}

func part2(in string) int {
	dat := utils.Yolo(aoc.ParseStrings(in, aoc.ReplaceAll("\n", "")))[0]
	return findMinimalInstructions(dat)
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
