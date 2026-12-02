package main

import (
	_ "embed"
	"testing"

	"github.com/en0/aoc2026/internal/aoctest"
)

func TestDay(t *testing.T) {
	aoctest.Run(t, []aoctest.TestCase{
		{Name: "p1.given", Fn: part1, Input: "obbvb", Want: 16},
		{Name: "p1.roygbv", Fn: part1, Input: "roygbv", Want: 11},
		{Name: "p1.vbgyor", Fn: part1, Input: "vbgyor", Want: 30},
		{Name: "p1.vvvvvv", Fn: part1, Input: "vvvvvv", Want: 35},
		{Name: "p2.given", Fn: part2, Input: "rybryb", Want: 32},
		{Name: "p2.vrvbvg", Fn: part2, Input: "vrvbvg", Want: 33},
		{Name: "p2.groovyyoyo", Fn: part2, Input: "groovyyoyo", Want: 55},
		{Name: "p2.roygbvroygbvroygbv", Fn: part2, Input: "roygbvroygbvroygbv", Want: 103},
	})
}
