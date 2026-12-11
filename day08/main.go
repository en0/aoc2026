package main

import (
	_ "embed"
	"fmt"
	"math"
	"strconv"

	"github.com/en0/aoc2026/internal/aoc"
	"github.com/en0/aoc2026/internal/aoc/seq"
	"github.com/en0/aoc2026/internal/aoc/utils"
)

type Puzzle struct {
	Seed string
	Start int
	Length int
}

//go:embed puzzle.txt
var input string

func loadPuzzle(in string, startOffset int) Puzzle {
	parts := utils.Yolo(aoc.ParseStrings(in, aoc.SplitLnTrimAndFilter()...))
	return Puzzle{
		Seed: parts[0][6:],
		Start: utils.Yolo(strconv.Atoi(parts[1][16:])) + startOffset,
		Length: utils.Yolo(strconv.Atoi(parts[2][17:])),
	}
}

func chunkIndex(b, l int) int {
    return int((1 + math.Sqrt(float64(1+8*(b-l)))) / 2)
}

func triangular(x int) int {
	return x*(x+1)/2
}

func charAt(seed string, c int) rune {
    if c < len(seed) {
		return rune(seed[c])
	}
	a := chunkIndex(c, len(seed))
	b := len(seed) + triangular(a-1)
	return charAt(seed, (2*a-2)-(c-b))
}

func getPassword(in string, startOffset int) string {
	var ans []rune
	p := loadPuzzle(in, startOffset)
	for i := range p.Length {
		ans = append(ans, charAt(p.Seed, p.Start+i-1))
	}
	return string(ans)
}

// Just a dodgy checksum since unit-tests are int based.
func dodyChecksum(s string) int {
	return seq.Reduce([]rune(s), 0, func(i int, r rune) int {
		return int(r) + i
	})
}

func part1(in string) int {
	return dodyChecksum(getPassword(in, 0))
}

func part2(in string) int {
	return dodyChecksum(getPassword(in, 100000000000000))
}

func main() {
	fmt.Println("\nPart 1 ------")
	result1 := getPassword(input, 0)
	fmt.Println("  Result:", result1)

	fmt.Println("\nPart 2 ------")
	result2 := getPassword(input, 100000000000000)
	fmt.Println("  Result:", result2)
}
