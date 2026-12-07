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

func (v Vec2) String() string {
	return fmt.Sprintf("(%d,%d)", v.X, v.Y)
}

type MatrixBounds struct {
	XMin int
	YMin int
	XMax int
	YMax int
}

type Matrix[T any] struct {
	dat map[Vec2]T
	xMin, yMin, xMax, yMax int
}

func (m *Matrix[T]) FirstFunc(fn func(loc Vec2, val T) bool) (Vec2, bool) {
	for _, k := range m.Keys() {
		v, _ := m.Get(k)
		if fn(k, v) {
			return k, true
		}
	}
	return Vec2{}, false
}

func (m *Matrix[T]) Set(loc Vec2, val T) {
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

func (m *Matrix[T]) Get(loc Vec2) (T, bool) {
	var zero T
	if m.dat == nil {
		return zero, false
	}
	v, b := m.dat[loc]
	return v, b
}

func (m *Matrix[T]) UnSet(loc Vec2) {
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

func (m *Matrix[T]) HasKey(loc Vec2) bool {
	_, found := m.Get(loc)
	return found
}

func (m *Matrix[T]) Keys() []Vec2 {
	return slices.SortedFunc(maps.Keys(m.dat), func(a, b Vec2) int {
		if c := cmp.Compare(a.Y, b.Y); c != 0 {
			return c
		}
		return cmp.Compare(a.X, b.X)
	})
}

func (m *Matrix[T]) Values() []T {
	var ret []T
	for _, k := range m.Keys() {
		v, _ := m.Get(k)
		ret = append(ret, v)
	}
	return ret
}

func (m *Matrix[T]) Clear() {
	m.dat = nil
}

func (m *Matrix[T]) Bounds() MatrixBounds {
	return MatrixBounds{
		XMin: m.xMin, YMin: m.yMin,
		XMax: m.xMax, YMax: m.yMax,
	}
}

func (m Matrix[T]) Translate(offset Vec2) Matrix[T] {
	var ret Matrix[T]
	for _, k := range m.Keys() {
		v, _ := m.Get(k)
		ret.Set(k.Add(offset), v)
	}
	return ret
}

func (m Matrix[T]) FlipX() Matrix[T] {
	var ret Matrix[T]
	for _, k := range m.Keys() {
		v, _ := m.Get(k)
		ret.Set(Vec2{X: -k.X, Y: k.Y}, v)
	}
	return ret
}

func (m Matrix[T]) FlipY() Matrix[T] {
	var ret Matrix[T]
	for _, k := range m.Keys() {
		v, _ := m.Get(k)
		ret.Set(Vec2{X: k.X, Y: -k.Y}, v)
	}
	return ret
}

func (m Matrix[T]) RotateCW() Matrix[T] {
	var ret Matrix[T]
	for _, k := range m.Keys() {
		v, _ := m.Get(k)
		ret.Set(Vec2{X: k.Y, Y: -k.X}, v)
	}
	return ret
}

func (m Matrix[T]) RotateCC() Matrix[T] {
	var ret Matrix[T]
	for _, k := range m.Keys() {
		v, _ := m.Get(k)
		ret.Set(Vec2{X: -k.Y, Y: k.X}, v)
	}
	return ret
}
