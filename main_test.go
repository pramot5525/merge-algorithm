package main

import (
	"reflect"
	"testing"
)

func TestMerge(t *testing.T) {
	tests := []struct {
		name string
		a    []int
		b    []int
		c    []int
		want []int
	}{
		{
			name: "merges mixed input",
			a:    []int{3, 2, 1},
			b:    []int{4, 5, 8},
			c:    []int{6, 7, 9},
			want: []int{1, 2, 3, 4, 5, 6, 7, 8, 9},
		},

		{
			name: "merges mixed input len of slices",
			a:    []int{100, 32, 3, 1},
			b:    []int{4, 5, 8},
			c:    []int{9, 6},
			want: []int{1, 3, 4, 5, 6, 8, 9, 32, 100},
		},
		{
			name: "handles empty slices",
			a:    []int{},
			b:    []int{2, 1},
			c:    []int{},
			want: []int{1, 2},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := merge(test.a, test.b, test.c)
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("merge(%v, %v, %v) = %v, want %v", test.a, test.b, test.c, got, test.want)
			}
		})
	}
}
