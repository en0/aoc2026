package aoc

import (
	"strconv"
	"strings"
)

type Input string

func (c Input) AsIntArray() []int {
	var result []int
	for _, l := range strings.Split(strings.TrimSpace(string(c)), "\n") {
		if i, err := strconv.Atoi(l); err == nil {
			result = append(result, i)
		} else {
			panic("Input has non-int characters.")
		}
	}
	return result
}
