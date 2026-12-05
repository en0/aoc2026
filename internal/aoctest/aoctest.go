package aoctest

import (
	"testing"

	"github.com/en0/aoc2026/internal/aoc"
)

type TestCase struct {
	Name  string
	Input aoc.Input
	Want  int
	Fn    func(aoc.Input) int
}

func Run(t *testing.T, tests []TestCase) {
	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			if got := tt.Fn(tt.Input); got != tt.Want {
				t.Fatalf("got %d, want %d", got, tt.Want)
			}
		})
	}
}

type TestCase2 struct {
	Name  string
	Input string
	Want  int
	Fn    func(string) int
}

func Run2(t *testing.T, tests []TestCase) {
	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			if got := tt.Fn(tt.Input); got != tt.Want {
				t.Fatalf("got %d, want %d", got, tt.Want)
			}
		})
	}
}
