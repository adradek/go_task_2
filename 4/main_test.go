package main

import (
	"slices"
	"testing"
)

func TestSliceDifference(t *testing.T) {
	tests := []struct {
		name     string
		base     []string
		excluded []string
		want     []string
	}{
		{
			name:     "regular",
			base:     []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"},
			excluded: []string{"banana", "date", "fig"},
			want:     []string{"apple", "cherry", "43", "lead", "gno1"},
		},
		{name: "no overlap", base: []string{"b", "a"}, excluded: []string{"x", "y"}, want: []string{"a", "b"}},
		{name: "all elements excluded", base: []string{"a", "b"}, excluded: []string{"b", "a", "extra"}, want: []string{}},
		{name: "empty base", base: []string{}, excluded: []string{"a"}, want: []string{}},
		{name: "nil base", base: nil, excluded: []string{"a"}, want: nil},
		{name: "empty excluded", base: []string{"b", "a"}, excluded: []string{}, want: []string{"a", "b"}},
		{name: "nil excluded", base: []string{"b", "a"}, excluded: nil, want: []string{"a", "b"}},
		{name: "nil inputs", base: nil, excluded: nil, want: nil},
		{name: "base with duplicates", base: []string{"b", "a", "a", "c", "c"}, excluded: []string{"b"}, want: []string{"a", "c"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			baseBefore := slices.Clone(test.base)
			excludedBefore := slices.Clone(test.excluded)

			got := sliceDifference(test.base, test.excluded)

			if !slices.Equal(test.base, baseBefore) {
				t.Errorf("base changed: got %q, want %q", test.base, baseBefore)
			}
			if !slices.Equal(test.excluded, excludedBefore) {
				t.Errorf("excluded changed: got %q, want %q", test.excluded, excludedBefore)
			}
			slices.Sort(got)
			slices.Sort(test.want)
			if !slices.Equal(got, test.want) {
				t.Errorf("sliceDifference(%q, %q): expected %q, got: %q",
					baseBefore, excludedBefore, test.want, got)
			}
		})
	}
}
