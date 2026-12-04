package main

import (
	"slices"
	"testing"
)

func TestSliceOfRandomInts(t *testing.T) {
	tests := []struct {
		name    string
		length  int
		min     int
		max     int
		wantErr bool
	}{
		{name: "regular", length: 10, min: 0, max: 100},
		{name: "negative length", length: -1, min: 0, max: 100, wantErr: true},
		{name: "invalid range", length: 10, min: 100, max: 0, wantErr: true},
		{name: "empty slice", length: 0, min: 0, max: 100},
		{name: "equal bounds", length: 3, min: 7, max: 7},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := sliceOfRandomInts(test.length, test.min, test.max)

			if test.wantErr {
				if err == nil {
					t.Error("expected an error, got nil")
				}
				if got != nil {
					t.Errorf("expected a nil slice on error, got %v", got)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != test.length {
				t.Fatalf("expected length %d, got %d", test.length, len(got))
			}
			for i, value := range got {
				if value < test.min || value > test.max {
					t.Errorf("got[%d] = %d, expected a value in [%d, %d]", i, value, test.min, test.max)
				}
			}
		})
	}
}

func TestSliceExample(t *testing.T) {
	tests := []struct {
		name string
		orig []int
		want []int
	}{
		{name: "just regular slice", orig: []int{1, 2, 3, 4, 5, 6, 7, 8}, want: []int{2, 4, 6, 8}},
		{name: "epmty", orig: []int{}, want: []int{}},
		{name: "odds only", orig: []int{1, 3, 5, 7}, want: []int{}},
		{name: "even only", orig: []int{2, 4, 6, 8}, want: []int{2, 4, 6, 8}},
		{name: "with zeros and negatives", orig: []int{-2, -3, 0, 5, 8}, want: []int{-2, 0, 8}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			copy := slices.Clone(test.orig)
			got := sliceExample(test.orig)

			if !slices.Equal(got, test.want) {
				t.Errorf("got %v, expected: %v", got, test.want)
			}

			if len(got) > 0 {
				got[0] += 1
			}
			if !slices.Equal(test.orig, copy) {
				t.Errorf("Original slice must not change, but it does. Expected: %v, got: %v", copy, test.orig)
			}
		})
	}
}

func TestAddElements(t *testing.T) {
	tests := []struct {
		name  string
		orig  []int
		value int
		want  []int
	}{
		{name: "regular", orig: []int{1, 2, 3}, value: 5, want: []int{1, 2, 3, 5}},
		{name: "empty", orig: []int{}, value: 5, want: []int{5}},
		{name: "nil", orig: nil, value: 5, want: []int{5}},
		{name: "with large capacity", orig: make([]int, 3, 10), value: 5, want: []int{0, 0, 0, 5}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			copy := slices.Clone(test.orig)
			got := addElements(test.orig, test.value)

			if !slices.Equal(got, test.want) {
				t.Errorf("got %v, expected: %v", got, test.want)
			}

			if len(got) > 0 {
				got[0] += 1
			}
			if !slices.Equal(test.orig, copy) {
				t.Errorf("Original slice must not change, but it does. Expected: %v, got: %v", copy, test.orig)
			}
		})
	}
}

func TestCopySlice(t *testing.T) {
	tests := []struct {
		name string
		orig []int
		want []int
	}{
		{name: "regular", orig: []int{1, 2, 3}, want: []int{1, 2, 3}},
		{name: "empty", orig: make([]int, 0, 4), want: []int{}},
		{name: "nil", orig: nil, want: nil},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			copy := slices.Clone(test.orig)
			got := copySlice(test.orig)

			if !slices.Equal(got, test.want) {
				t.Errorf("got %v, expected: %v", got, test.want)
			}

			if len(got) > 0 {
				got[0] += 1
			}
			if !slices.Equal(test.orig, copy) {
				t.Errorf("Original slice must not change, but it does. Expected: %v, got: %v", copy, test.orig)
			}
		})
	}
}

func TestRemoveElement(t *testing.T) {
	tests := []struct {
		name    string
		orig    []int
		index   int
		want    []int
		wantErr bool
	}{
		{name: "regular", orig: []int{1, 2, 3, 4, 5}, index: 3, want: []int{1, 2, 3, 5}, wantErr: false},
		{name: "empty", orig: []int{}, index: 0, want: nil, wantErr: true},
		{name: "nil", orig: nil, index: 0, want: nil, wantErr: true},
		{name: "negative index", orig: []int{1, 2}, index: -1, want: nil, wantErr: true},
		{name: "large index", orig: []int{1, 2}, index: 4, want: nil, wantErr: true},
		{name: "single element", orig: []int{1}, index: 0, want: []int{}, wantErr: false},
		{name: "edge: first element", orig: []int{1, 2, 3}, index: 0, want: []int{2, 3}, wantErr: false},
		{name: "edge: last element", orig: []int{1, 2, 3}, index: 2, want: []int{1, 2}, wantErr: false},
		{name: "edge: index = len", orig: []int{1, 2, 3}, index: 3, want: nil, wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			copy := slices.Clone(test.orig)
			got, err := removeElement(test.orig, test.index)

			if test.wantErr && err == nil {
				t.Errorf("Error was expected, but got nil")
			}
			if !test.wantErr && err != nil {
				t.Errorf("Error was not expected, but got %v", err)
			}
			if !slices.Equal(got, test.want) {
				t.Errorf("Wrong result! Got %v, expected: %v", got, test.want)
			}

			if len(got) > 0 {
				got[0] += 1
			}
			if !slices.Equal(test.orig, copy) {
				t.Errorf("Original slice must not change, but it does. Expected: %v, got: %v", copy, test.orig)
			}
		})
	}
}
