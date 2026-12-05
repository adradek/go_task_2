package main

import (
	"maps"
	"testing"
)

type state = map[string]int

func TestAdd(t *testing.T) {
	tests := []struct {
		name    string
		initial state
		key     string
		value   int
		want    state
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

func TestRemove(t *testing.T) {
	tests := []struct {
		name    string
		initial state
		key     string
		want    state
	}{
		{name: "regular", initial: state{"one": 1, "two": 2, "three": 3}, key: "three", want: state{"one": 1, "two": 2}},
		{name: "empty", initial: state{}, key: "three", want: state{}},
		{name: "nil", initial: nil, key: "three", want: nil},
		{name: "no such key", initial: state{"one": 1, "two": 2, "three": 3}, key: "four", want: state{"one": 1, "two": 2, "three": 3}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			p := new(StringIntMap)
			p.storage = test.initial

			p.Remove(test.key)
			got := p.storage
			if !maps.Equal(got, test.want) {
				t.Errorf("expected: %v, got: %v", test.want, got)
			}
		})
	}
}

func TestGet(t *testing.T) {
	tests := []struct {
		name    string
		storage state
		key     string
		want    int
		wantOk  bool
	}{
		{name: "regular", storage: state{"one": 1, "two": 2}, key: "two", want: 2, wantOk: true},
		{name: "not found", storage: state{"one": 1, "two": 2}, key: "three", want: 0, wantOk: false},
		{name: "empty", storage: state{}, key: "three", want: 0, wantOk: false},
		{name: "nil", storage: nil, key: "three", want: 0, wantOk: false},
		{name: "legal zero", storage: state{"zero": 0}, key: "zero", want: 0, wantOk: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			p := new(StringIntMap)
			p.storage = test.storage

			got, ok := p.Get(test.key)
			if got != test.want {
				t.Errorf("expected: %v, got: %v", test.want, got)
			}
			if ok != test.wantOk {
				t.Errorf("expected ok to be: %v, got: %v", test.wantOk, ok)
			}
		})
	}
}

func TestExists(t *testing.T) {
	tests := []struct {
		name    string
		storage state
		key     string
		want    bool
	}{
		{name: "regular", storage: state{"one": 1, "two": 2}, key: "two", want: true},
		{name: "not found", storage: state{"one": 1, "two": 2}, key: "three", want: false},
		{name: "empty", storage: state{}, key: "three", want: false},
		{name: "nil", storage: nil, key: "three", want: false},
		{name: "legal zero", storage: state{"zero": 0}, key: "zero", want: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			p := new(StringIntMap)
			p.storage = test.storage

			got := p.Exists(test.key)
			if got != test.want {
				t.Errorf("expected: %v, got: %v", test.want, got)
			}
		})
	}
}

func TestCopy(t *testing.T) {
	tests := []struct {
		name    string
		initial state
		want    state
	}{
		{name: "regular", initial: state{"one": 1, "two": 2}, want: state{"one": 1, "two": 2}},
		{name: "empty", initial: state{}, want: state{}},
		{name: "nil", initial: nil, want: nil},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			p := new(StringIntMap)
			p.storage = test.initial

			copy := p.Copy()
			if !maps.Equal(copy, test.want) {
				t.Errorf("expected: %v, got: %v", test.want, copy)
			}

			if p.storage == nil {
				return
			}

			newKey := "something_new"
			copy[newKey] = 100
			if _, ok := p.storage[newKey]; ok {
				t.Errorf("Copy should be independant piece of data, but is not")
			}
		})
	}
}
