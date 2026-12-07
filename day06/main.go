package main

import (
	_ "embed"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/en0/aoc2026/internal/aoc"
	"github.com/en0/aoc2026/internal/aoc/ds"
	"github.com/en0/aoc2026/internal/aoc/seq"
	"github.com/en0/aoc2026/internal/aoc/utils"
)

type NodeDeets struct {
	x int
	y int
	e []int
	id int
}

func (n NodeDeets) Vec2() ds.Vec2 {
	return ds.Vec2{X: n.x, Y: n.y}
}

func (n NodeDeets) String() string {
	return fmt.Sprintf("<(%d,%d): %d -> %v>", n.x, n.y, n.id, n.e)
}

//go:embed puzzle.txt
var input string

func parseInput(in string) map[int][]int {
	bulbs := make(map[int][]int)
	_, err := aoc.ParseWith(in, func(s string) (int, error) {
		parts := strings.SplitN(s, "-", 2)
		bulb := utils.Yolo(strconv.Atoi(parts[0]))
		for adj := range strings.SplitSeq(parts[1], ",") {
			n := utils.Yolo(strconv.Atoi(adj))
			bulbs[bulb] = append(bulbs[bulb], n)
			bulbs[n] = append(bulbs[n], bulb)
		}
		return 0, nil
	}, aoc.SplitLines(), aoc.TrimSpace(), aoc.FilterSpace())
	if err != nil {
		panic(err)
	}
	return bulbs
}

func buildGrid(in string) ds.Matrix[int] {

	graph := parseInput(in)
	grid := ds.Matrix[int]{}

	// corner stores the id of a node that is one of the 4 corners in the graph
	corner := seq.FirstOrDefault(maps.Keys(graph), -1, func(i int) bool {
		return len(graph[i]) == 2
	})

	// wallNodes stores metadata for each node.
	var wallNodes []NodeDeets

	// seen tracks nodes we have already visited
	seen := ds.Set[int]{}

	// visit each node of a wall and add them to the wallNodes list
	ds.DrainQueue(func(cur NodeDeets, push func(NodeDeets)) bool {
		seen.Add(cur.id)
		wallNodes = append(wallNodes, cur)
		if cur.id == corner || len(cur.e) == 3 {
			for _, e := range cur.e {
				if !seen.Contains(e) && len(graph[e]) < 4 {
					push(NodeDeets{id: e, x: cur.x + 1, y: 0, e: graph[e]})
					return true
				}
			}
		}
		return true
	}, NodeDeets{id: corner, x: 0, y: 0, e: graph[corner]})

	seen.Clear()

	// Seed the queue with the wallNodes. for each item, push it's children into assuming we move
	// down the y axis. Because the first 3 modes are on a wall, duplicates (with the wrong x/y
	// values) will be discarded.
	ds.DrainQueue(func(cur NodeDeets, push func(NodeDeets)) bool {
		if !seen.Add(cur.id) {
			return true
		}
		grid.Set(cur.Vec2(), cur.id)
		for _, e := range cur.e {
			push(NodeDeets{id: e, x: cur.x, y: cur.y + 1, e: graph[e]})
		}

		return true
	}, wallNodes...)

	return grid
}

func part1(in string) int {
	grid := buildGrid(in)
	b := grid.Bounds()
	ans, _ := grid.Get(ds.Vec2{
		X: b.XMax / 2,
		Y: b.YMax / 2,
	})
	return ans
}

func orientGrid(g ds.Matrix[int], alig map[ds.Vec2]int) ds.Matrix[int] {
	type action func() bool
	var translate action
	var rotate action
	var flip action
	keys := slices.Collect(maps.Keys(alig))
	translate = func () bool {
		anchor, _ := g.FirstFunc(func(loc ds.Vec2, val int) bool {
			return val == alig[keys[0]]
		})
		offset := ds.Vec2{X: keys[0].X - anchor.X, Y: keys[0].Y - anchor.Y}
		g = g.Translate(offset)
		ret := true
		for _, k := range keys {
			v, found := g.Get(k)
			if !found {
				ret = false
			}
			if v != alig[k] {
				ret = false
			}
		}
		return ret
	}
	rotate = func() bool {
		g = g.RotateCW()
		return translate()
	}
	flip = func() bool {
		g = g.FlipX()
		return translate()
	}

	for _, a := range []action{
		rotate, rotate, rotate, rotate,
		flip, rotate, rotate, rotate,
	} {
		if a() {
			return g
		}
	}
	return g
}

func part2(in string) int {
	a := part2Real(in, 7, map[ds.Vec2]int{
		{X: 11, Y: 20}: 1,
		{X: 10, Y: 22}: 2,
		{X: 12, Y: 20}: 3,
	})
	return a.X * a.Y
}

func part2Real(in string, id int, alignment map[ds.Vec2]int) ds.Vec2 {
	grid := buildGrid(in)
	newGrid := orientGrid(grid, alignment)
	ans, _ := newGrid.FirstFunc(func(loc ds.Vec2, val int) bool {
		return val == id
	})
	return ans
}

func main() {
	var result int
	fmt.Println("\nPart 1 ------")
	result = part1(input)
	fmt.Println("  Result:", result)

	fmt.Println("\nPart 2 ------")
	result2 := part2Real(input, 2026, map[ds.Vec2]int{
		{X: 47, Y: 30}: 1,
		{X: 29, Y: 59}: 2,
		{X: 56, Y: 35}: 3,
	})
	fmt.Println("  Result:", result2)
}
