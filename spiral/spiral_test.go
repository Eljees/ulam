package spiral

import (
	"testing"
)

func TestSpiral_NewSpiral(t *testing.T) {
	cases := []struct {
		// start: number to start with in the center
		start int
		// n: numbers to make space for
		n   int
		wantNumbers [][]int
	}{
		{1, 1, [][]int{{0}}},
		{3, 1, [][]int{{0}}},
		{1, 2, [][]int{{0, 0}, {0, 0}}},
		{1, 3, [][]int{{0, 0}, {0, 0}}},
		{1, 4, [][]int{{0, 0}, {0, 0}}},
		{1, 5, [][]int{{0, 0, 0}, {0, 0, 0}, {0, 0, 0}}},
		{1, 6, [][]int{{0, 0, 0}, {0, 0, 0}, {0, 0, 0}}},
		{3, 3, [][]int{{0, 0}, {0, 0}}},
	}
	for _, c := range cases {
		got := NewSpiral(c.start, c.n).numbers
		if !equalMatrices(got, c.wantNumbers) {
			t.Errorf("NewSpiral(%d, %d)==%d, want: %d", c.start, c.n, got, c.wantNumbers)
		}
	}
}

func TestSpiral_FillSpiral(t *testing.T) {
	tests := []struct {
		name string
		// Fill the spiral from (start) with (n) numbers.
		start int
		n int
		// Wanted output
		want [][]int
	}{
		{"1..1", 1, 1, [][]int{{1}}},
		{"3..3", 3, 1, [][]int{{3}}},
		{"1..2", 1, 2, [][]int{{0, 0}, {1, 2}}},
		{"1..3", 1, 3, [][]int{{0, 3}, {1, 2}}},
		{"1..4", 1, 4, [][]int{{4, 3}, {1, 2}}},
		{"1..5", 1, 5, [][]int{{5, 4, 3}, {0, 1, 2}, {0, 0, 0}}},
		{"1..9", 1, 9, [][]int{{5, 4, 3}, {6, 1, 2}, {7, 8, 9}}},
		{"1..9", 1, 9, [][]int{{5, 4, 3}, {6, 1, 2}, {7, 8, 9}}},
		{"11..19", 11, 9, [][]int{{15, 14, 13}, {16, 11, 12}, {17, 18, 19}}},
		{"1..10", 1, 10, [][]int{{0, 0, 0, 0}, {5, 4, 3, 0}, {6, 1, 2, 0}, {7, 8, 9, 10}}},
		{"1..11", 1, 11, [][]int{{0, 0, 0, 0}, {5, 4, 3, 0}, {6, 1, 2, 11}, {7, 8, 9, 10}}},
		{"1..13", 1, 13, [][]int{{0, 0, 0, 13}, {5, 4, 3, 12}, {6, 1, 2, 11}, {7, 8, 9, 10}}},
		{"1..16", 1, 16, [][]int{{16, 15, 14, 13}, {5, 4, 3, 12}, {6, 1, 2, 11}, {7, 8, 9, 10}}},
		{"1..17", 1, 17, [][]int{{17, 16, 15, 14, 13}, {0, 5, 4, 3, 12}, {0, 6, 1, 2, 11}, {0, 7, 8, 9, 10}, {0, 0, 0, 0, 0}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sp := NewSpiral(tt.start, tt.n)
			sp.FillSpiral()
			got := sp.numbers
			if !equalMatrices(got, tt.want) {
				t.Errorf("FillSpiral on Spiral(%d)==%d, want: %d", tt.n, got, tt.want)
			}
		})
	}
}
