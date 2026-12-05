package aoctest

import (
	"testing"
)

type TestCase struct {
	Name  string
	Input string
	Want  int
	Fn    func(string) int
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
