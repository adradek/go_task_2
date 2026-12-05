package main

import (
	"slices"
	"testing"
)

func TestSliceIntersection(t *testing.T) {
	tests := []struct {
		name   string
		slice1 []int
		slice2 []int
		wantOk bool
		want   []int
	}{
		{
			name:   "regular",
			slice1: []int{65, 3, 58, 678, 64},
			slice2: []int{64, 2, 3, 43},
			wantOk: true,
			want:   []int{64, 3},
		},
		{name: "no overlap", slice1: []int{1, 2}, slice2: []int{3, 4}, wantOk: false, want: []int{}},
		{name: "all elements overlap", slice1: []int{3, 1, 2}, slice2: []int{2, 3, 1}, wantOk: true, want: []int{1, 2, 3}},
		{name: "empty first slice", slice1: []int{}, slice2: []int{1, 2}, wantOk: false, want: []int{}},
		{name: "empty second slice", slice1: []int{1, 2}, slice2: []int{}, wantOk: false, want: []int{}},
		{name: "nil first slice", slice1: nil, slice2: []int{1, 2}, wantOk: false, want: []int{}},
		{name: "nil second slice", slice1: []int{1, 2}, slice2: nil, wantOk: false, want: []int{}},
		{name: "nil inputs", slice1: nil, slice2: nil, wantOk: false, want: []int{}},
		{name: "duplicates in first slice", slice1: []int{1, 1, 2, 2}, slice2: []int{2, 1}, wantOk: true, want: []int{1, 2}},
		{name: "duplicates in second slice", slice1: []int{1, 2}, slice2: []int{2, 2, 1, 1}, wantOk: true, want: []int{1, 2}},
		{name: "zero and negatives", slice1: []int{-3, 0, 2, 4}, slice2: []int{0, -3, 9}, wantOk: true, want: []int{-3, 0}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			firstBefore := slices.Clone(test.slice1)
			secondBefore := slices.Clone(test.slice2)

			ok, got := sliceIntersection(test.slice1, test.slice2)

			if ok != test.wantOk {
				t.Errorf("intersection flag: got %t, want %t", ok, test.wantOk)
			}
			if !slices.Equal(test.slice1, firstBefore) {
				t.Errorf("slice1 changed: got %v, want %v", test.slice1, firstBefore)
			}
			if !slices.Equal(test.slice2, secondBefore) {
				t.Errorf("slice2 changed: got %v, want %v", test.slice2, secondBefore)
			}

			slices.Sort(got)
			slices.Sort(test.want)
			if !slices.Equal(got, test.want) {
				t.Errorf("intersection: got %v, want %v (ignoring order)", got, test.want)
			}
		})
	}
}
