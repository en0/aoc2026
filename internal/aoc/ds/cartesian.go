package ds

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	"github.com/en0/aoc2026/internal/aoc/utils"
)

type Vec2 struct {
	X int
	Y int
}

func (v Vec2) Add(other Vec2) Vec2 {
	return Vec2{
		X: v.X + other.X,
		Y: v.Y + other.Y,
	}
}

func (v Vec2) ManhattanDistance(other Vec2) Vec2 {
	return Vec2{
		X: utils.AbsInt(v.X - other.X),
		Y: utils.AbsInt(v.Y - other.Y),
	}
}

func (v Vec2) Neighbors() []Vec2 {
	return []Vec2 {
		{v.X-1, v.Y-1},
		{v.X, v.Y-1},
		{v.X+1, v.Y-1},
		{v.X-1, v.Y},
		{v.X+1, v.Y},
		{v.X-1, v.Y+1},
		{v.X, v.Y+1},
		{v.X+1, v.Y+1},
	}
}

func (v Vec2) OrthogonalNeighbors() []Vec2 {
	return []Vec2 {
		{v.X, v.Y-1},
		{v.X-1, v.Y},
		{v.X+1, v.Y},
		{v.X, v.Y+1},
	}
}

func (v Vec2) DiagonalNeighbors() []Vec2 {
	return []Vec2 {
		{v.X-1, v.Y-1},
		{v.X+1, v.Y-1},
		{v.X-1, v.Y+1},
		{v.X+1, v.Y+1},
	}
}

func (v Vec2) String() string {
	return fmt.Sprintf("(%d,%d)", v.X, v.Y)
}

type GridBounds struct {
	XMin int
	YMin int
	XMax int
	YMax int
}

type Grid[T any] struct {
	dat map[Vec2]T
	xMin, yMin, xMax, yMax int
}

func (m *Grid[T]) FirstKeyFunc(fn func(loc Vec2, val T) bool) (Vec2, bool) {
	for _, k := range m.Keys() {
		v, _ := m.Get(k)
		if fn(k, v) {
			return k, true
		}
	}
	return Vec2{}, false
}

func (m *Grid[T]) Set(loc Vec2, val T) {
	if m.dat == nil {
		m.dat = make(map[Vec2]T)
		m.xMin, m.yMin = loc.X, loc.Y
		m.xMax, m.yMax = loc.X, loc.Y
	}
	m.xMin = min(m.xMin, loc.X)
	m.yMin = min(m.yMin, loc.Y)
	m.xMax = max(m.xMax, loc.X)
	m.yMax = max(m.yMax, loc.Y)
	m.dat[loc] = val
}

func (m *Grid[T]) Get(loc Vec2) (T, bool) {
	var zero T
	if m.dat == nil {
		return zero, false
	}
	v, b := m.dat[loc]
	return v, b
}

func (m *Grid[T]) UnSet(loc Vec2) {
	delete(m.dat, loc)
	first := true
	for _, k := range m.Keys() {
		if first {
			first = false
			m.xMin, m.yMin = k.X, k.Y
			m.xMax, m.yMax = k.X, k.Y
		} else {
			m.xMin = min(m.xMin, k.X)
			m.yMin = min(m.yMin, k.Y)
			m.xMax = max(m.xMax, k.X)
			m.yMax = max(m.yMax, k.Y)
		}
	}
}

func (m *Grid[T]) HasKey(loc Vec2) bool {
	_, found := m.Get(loc)
	return found
}

func (m *Grid[T]) Keys() []Vec2 {
	return slices.SortedFunc(maps.Keys(m.dat), func(a, b Vec2) int {
		if c := cmp.Compare(a.Y, b.Y); c != 0 {
			return c
		}
		return cmp.Compare(a.X, b.X)
	})
}

func (m *Grid[T]) Values() []T {
	var ret []T
	for _, k := range m.Keys() {
		v, _ := m.Get(k)
		ret = append(ret, v)
	}
	return ret
}

func (m *Grid[T]) Clear() {
	m.dat = nil
}

func (m *Grid[T]) Bounds() GridBounds {
	return GridBounds{
		XMin: m.xMin, YMin: m.yMin,
		XMax: m.xMax, YMax: m.yMax,
	}
}

func (m Grid[T]) Translate(offset Vec2) Grid[T] {
	var ret Grid[T]
	for _, k := range m.Keys() {
		v, _ := m.Get(k)
		ret.Set(k.Add(offset), v)
	}
	return ret
}

func (m Grid[T]) FlipX() Grid[T] {
	var ret Grid[T]
	for _, k := range m.Keys() {
		v, _ := m.Get(k)
		ret.Set(Vec2{X: -k.X, Y: k.Y}, v)
	}
	return ret
}

func (m Grid[T]) FlipY() Grid[T] {
	var ret Grid[T]
	for _, k := range m.Keys() {
		v, _ := m.Get(k)
		ret.Set(Vec2{X: k.X, Y: -k.Y}, v)
	}
	return ret
}

func (m Grid[T]) RotateCW() Grid[T] {
	var ret Grid[T]
	for _, k := range m.Keys() {
		v, _ := m.Get(k)
		ret.Set(Vec2{X: k.Y, Y: -k.X}, v)
	}
	return ret
}

func (m Grid[T]) RotateCC() Grid[T] {
	var ret Grid[T]
	for _, k := range m.Keys() {
		v, _ := m.Get(k)
		ret.Set(Vec2{X: -k.Y, Y: k.X}, v)
	}
	return ret
}
