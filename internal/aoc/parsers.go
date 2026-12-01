package aoc

import (
	"strconv"
	"strings"
)

func InputAsIntArray(in string) []int {
	var result []int
	for _, l := range strings.Split(strings.TrimSpace(in), "\n") {
		if i, err := strconv.Atoi(l); err == nil {
			result = append(result, i)
		} else {
			panic("Input has non-int characters.")
		}
	}
	return result
}

