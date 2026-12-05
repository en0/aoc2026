package ds

import (
	"cmp"
	"iter"
	"slices"
)

type Point struct {
	X, Y int
}

type Grid struct {
	points map[Point]struct{}
	min    Point
	max    Point
}

// AddPoint adds the given point to the grid and updates the bounds.
// If a point is already in the grid, the operation does nothing.
func (g *Grid) AddPoint(p Point) {
	if g.HasPoint(p) {
		return
	}
	if g.points == nil {
		g.points = make(map[Point]struct{})
		g.min, g.max = p, p
	}
	g.min = Point{min(g.min.X, p.X), min(g.min.Y, p.Y)}
	g.max = Point{max(g.max.X, p.X), max(g.max.Y, p.Y)}
	g.points[p] = struct{}{}
}

// Bounds returns the min and max coordinates in the grid.
// The bool is false if the grid is empty
func (g *Grid) Bounds() (min, max Point, ok bool) {
	if len(g.points) == 0 {
		return Point{}, Point{}, false
	}
	return g.min, g.max, true
}

// HasPoint returns true if the given point exists in the grid. Else, false
func (g *Grid) HasPoint(p Point) bool {
	_, found := g.points[p]
	return found
}

// All returns a sequence containing each point in the grid.
func (g *Grid) All() iter.Seq[Point] {
	return func(yield func(Point) bool) {
		for p := range g.points {
			if !yield(p) {
				return
			}
		}
	}
}

// Points returns a slice of all the points in the grid.
// Order is not guarenteed
func (g *Grid) Points() []Point {
	return slices.Collect(g.All())
}

// SortedPoints returns points ordered top-to-bottom, then left-to-right.
func (g *Grid) SortedPoints() []Point {
	return slices.SortedFunc(g.All(), func(a, b Point) int {
		if c := cmp.Compare(a.Y, b.Y); c != 0 {
			return c
		}
		return cmp.Compare(a.X, b.X)
	})
}
