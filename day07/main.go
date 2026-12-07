package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"

	"github.com/en0/aoc2026/internal/aoc"
	"github.com/en0/aoc2026/internal/aoc/ds"
	"github.com/en0/aoc2026/internal/aoc/utils"
)

type WayPoint interface {
	Coords(m map[string]WayPoint) ds.Vec2
}

type DirectWayPoint struct { x, y int }
func (w DirectWayPoint) Coords(m map[string]WayPoint) ds.Vec2 {
	return ds.Vec2{X: w.x, Y: w.y}
}

type RelativeWayPoint struct { ref string; dX, dY int }
func (w RelativeWayPoint) Coords(m map[string]WayPoint) ds.Vec2 {
	return m[w.ref].Coords(m).Add(ds.Vec2{X: w.dX, Y: w.dY})
}

type BetweenWayPoint struct { wA, wB string }
func (w BetweenWayPoint) Coords(m map[string]WayPoint) ds.Vec2 {
	a := m[w.wA].Coords(m)
	b := m[w.wB].Coords(m)
	return b.Add(ds.Vec2{
		X: (a.X - b.X) / 2,
		Y: (a.Y - b.Y) / 2,
	})
}

//go:embed puzzle.txt
var input string

func parseInput(in string) map[string]WayPoint {
	ret := make(map[string]WayPoint)
	aoc.ParseWith(in, func(s string) (int, error) {
		parts := strings.Split(s, " ")
		var nw WayPoint
		switch len(parts) {
		case 4:
			xy := strings.SplitN(parts[3], ",", 2)
			nw = DirectWayPoint{
				x: utils.Yolo(strconv.Atoi(xy[0])),
				y: utils.Yolo(strconv.Atoi(xy[1])),
			}
		case 5:
			xy := strings.SplitN(parts[2], ",", 2)
			nw = RelativeWayPoint{
				ref: parts[4],
				dX: utils.Yolo(strconv.Atoi(xy[0])),
				dY: utils.Yolo(strconv.Atoi(xy[1])),
			}
		case 6:
			nw = BetweenWayPoint{
				wA: parts[3],
				wB: parts[5],
			}
		}
		ret[parts[0]] = nw
		return 0, nil
	}, aoc.SplitLines(), aoc.TrimSpace(), aoc.FilterSpace())
	return ret
}

func part1E(in string) ds.Vec2 {
	m := parseInput(in)
	return m["SHOVEL"].Coords(m)
}

func part1(in string) int {
	ret := part1E(in)
	return ret.X * ret.Y
}

func part2E(in string, ident string) ds.Vec2 {
	/*
	THIS IS JUST A SET OF LINEAR EQUATIONS!!!!

	A is at 10606,13707:
	>> A.x = 10606
	>> A.y = 13707

	B is +17,-161 from A:
	>> B.x - A.x = 17
	>> B.y - A.y = -161

	D is between E and B
	>> 2*D.x - E.x - B.x = 0
	>> 2*D.y - E.y - B.y = 0
	>> ** because D = (E + B) / 2 but we want the unknowns on one side

	with the rules presented this way, there is a approach
	https://en.wikipedia.org/wiki/Gaussian_elimination
	*/
	return ds.Vec2{}
}

func part2(in string) int {
	ret := part2E(in, "A")
	return ret.X * ret.Y
}

func main() {
	fmt.Println("\nPart 1 ------")
	result1 := part1E(input)
	fmt.Println("  Result:", result1)

	fmt.Println("\nPart 2 ------")
	result2 := part2E(input, "X")
	fmt.Println("  Result:", result2)
}
