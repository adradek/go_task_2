package main

import (
	"maps"
	"testing"
)

func TestStringIntMap(t *testing.T) {
	type state = map[string]int

	tests := []struct {
		name    string
		initial state
		key     string
		value   int
		want    map[string]int
	}{
		{name: "blank structure", initial: nil, key: "one", value: 1, want: state{"one": 1}},
		{name: "filled structure", initial: state{"one": 1}, key: "two", value: 2, want: state{"one": 1, "two": 2}},
		{name: "duplicated key", initial: state{"one": 0}, key: "one", value: 2, want: state{"one": 2}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			p := new(StringIntMap)
			p.storage = test.initial

			p.Add(test.key, test.value)
			got := p.storage
			if !maps.Equal(got, test.want) {
				t.Errorf("expected: %v, got: %v", test.want, got)
			}
		})
	}
}
