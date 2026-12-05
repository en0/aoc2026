package ds

import "testing"

func TestLinkedList(t *testing.T) {
	for _, tt := range []struct{
		name string
		test func(t *testing.T)
	} {
		{
			name: "push-left-peak-left",
			test: func(t *testing.T) {
				llist := NewLinkedList[int]()
				llist.PushLeft(10)
				if v, ok := llist.Left(); !ok || v != 10 {
					t.Fatalf("want 10, got %v", v)
				}
			},
		},
		{
			name: "push-left-peak-right",
			test: func(t *testing.T) {
				llist := NewLinkedList[int]()
				llist.PushLeft(10)
				if v, ok := llist.Right(); !ok || v != 10 {
					t.Fatalf("want 10, got %v", v)
				}
			},
		},
		{
			name: "push-left2-peak-right",
			test: func(t *testing.T) {
				llist := NewLinkedList[int]()
				llist.PushLeft(10)
				llist.PushLeft(20)
				if v, ok := llist.Right(); !ok || v != 10 {
					t.Fatalf("want 10, got %v", v)
				}
			},
		},
		{
			name: "push-left-count",
			test: func(t *testing.T) {
				llist := NewLinkedList[int]()
				llist.PushLeft(10)
				if v := llist.Len(); v != 1 {
					t.Fatalf("want 1, got %v", v)
				}
			},
		},
		{
			name: "push-right-peak-right",
			test: func(t *testing.T) {
				llist := NewLinkedList[int]()
				llist.PushRight(10)
				if v, ok := llist.Right(); !ok || v != 10 {
					t.Fatalf("want 10, got %v", v)
				}
			},
		},
		{
			name: "push-right-peak-left",
			test: func(t *testing.T) {
				llist := NewLinkedList[int]()
				llist.PushRight(10)
				if v, ok := llist.Left(); !ok || v != 10 {
					t.Fatalf("want 10, got %v", v)
				}
			},
		},
		{
			name: "push-right2-peak-left",
			test: func(t *testing.T) {
				llist := NewLinkedList[int]()
				llist.PushRight(10)
				llist.PushRight(20)
				if v, ok := llist.Left(); !ok || v != 10 {
					t.Fatalf("want 10, got %v", v)
				}
			},
		},
		{
			name: "push-right-count",
			test: func(t *testing.T) {
				llist := NewLinkedList[int]()
				llist.PushRight(10)
				if v := llist.Len(); v != 1 {
					t.Fatalf("want 1, got %v", v)
				}
			},
		},
		{
			name: "push-left-pop-left",
			test: func(t *testing.T) {
				llist := NewLinkedList[int]()
				llist.PushLeft(10)
				if v, ok := llist.PopLeft(); !ok || v != 10 {
					t.Fatalf("want 1, got %v", v)
				}
			},
		},
		{
			name: "pop-left-empty",
			test: func(t *testing.T) {
				llist := NewLinkedList[int]()
				if _, ok := llist.PopLeft(); ok {
					t.Fatalf("want false, got %v", ok)
				}
			},
		},
		{
			name: "pop-left-count",
			test: func(t *testing.T) {
				llist := NewLinkedList[int]()
				llist.PushLeft(10)
				llist.PopLeft()
				if v := llist.Len(); v != 0 {
					t.Fatalf("want 1, got %v", v)
				}
			},
		},
		{
			name: "push-right-pop-right",
			test: func(t *testing.T) {
				llist := NewLinkedList[int]()
				llist.PushRight(10)
				if v, ok := llist.PopRight(); !ok || v != 10 {
					t.Fatalf("want 1, got %v", v)
				}
			},
		},
		{
			name: "pop-right-empty",
			test: func(t *testing.T) {
				llist := NewLinkedList[int]()
				if _, ok := llist.PopRight(); ok {
					t.Fatalf("want false, got %v", ok)
				}
			},
		},
		{
			name: "pop-Right-count",
			test: func(t *testing.T) {
				llist := NewLinkedList[int]()
				llist.PushRight(10)
				llist.PopRight()
				if v := llist.Len(); v != 0 {
					t.Fatalf("want 1, got %v", v)
				}
			},
		},
		{
			name: "push-left-pop-right",
			test: func(t *testing.T) {
				llist := NewLinkedList[int]()
				llist.PushLeft(10)
				if v, ok := llist.PopRight(); !ok || v != 10 {
					t.Fatalf("want 1, got %v", v)
				}
			},
		},
		{
			name: "clear",
			test: func(t *testing.T) {
				llist := NewLinkedList[int]()
				llist.PushLeft(10)
				llist.Clear()
				if v := llist.Len(); v != 0 {
					t.Fatalf("len want 1, got %v", v)
				}
				if v := llist.IsEmpty(); !v {
					t.Fatalf("isempty want false, got %v", v)
				}
				if _, ok := llist.PopRight(); ok {
					t.Fatalf("pop-right want false, got %v", ok)
				}
				if _, ok := llist.PopLeft(); ok {
					t.Fatalf("pop-left want false, got %v", ok)
				}
			},
		},
	} {
		t.Run(tt.name, tt.test)
	}
}
