package main

import (
	_ "embed"
	"fmt"
)

//go:embed puzzle.txt
var input string


func part1(in string) int {
	return 0
}

func part2(in string) int {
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
