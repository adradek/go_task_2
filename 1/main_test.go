package main

import (
	"fmt"
	"slices"
	"testing"
)

func TestDetectType(t *testing.T) {
	tests := []struct {
		name string
		arg  any
		want string
	}{
		{name: "int", arg: 1, want: "int"},
		{name: "float64", arg: float64(1.1), want: "float64"},
		{name: "string", arg: "hello", want: "string"},
		{name: "bool", arg: true, want: "bool"},
		{name: "complex64", arg: complex64(1.1 + 2.2i), want: "complex64"},
		{name: "uint32", arg: uint32(2_000_000_000), want: "uint32"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := detectType(test.arg)
			if got != test.want {
				t.Errorf("detectType(%v) = %v, want %v", test.arg, got, test.want)
			}
		})
	}
}

func TestStringContainer(t *testing.T) {
	tests := []struct {
		name      string
		delimiter string
		values    []any
		want      string
	}{
		{name: "two ints", delimiter: "", values: []any{1, 2}, want: "12"},
		{name: "nothing", delimiter: "", values: []any{}, want: ""},
		{name: "two floats", delimiter: "", values: []any{3.1415, 2.7182}, want: "3.14152.7182"},
		{name: "complex, string and float", delimiter: "", values: []any{complex64(1i), "Phone", 1.111e1}, want: "(0+1i)Phone11.11"},
		{name: "fibonaci via comma", delimiter: ", ", values: []any{1, 1, 2, 3, 5, 8, 13}, want: "1, 1, 2, 3, 5, 8, 13"},
		{name: "booleans", delimiter: "", values: []any{true, false}, want: "truefalse"},
		{name: "one element with delimiter", delimiter: "-", values: []any{1828}, want: "1828"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := stringContainer(test.delimiter, test.values...)
			if got != test.want {
				t.Errorf("expected: %q, got: %q", test.want, got)
			}
		})
	}
}

func TestSliceOfRunes(t *testing.T) {
	tests := []struct {
		name string
		str  string
		want []rune
	}{
		{name: "ASCII", str: "hello", want: []rune{'h', 'e', 'l', 'l', 'o'}},
		{name: "empty", str: "", want: []rune{}},
		{name: "russian", str: "привет", want: []rune{'п', 'р', 'и', 'в', 'е', 'т'}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := sliceOfRunes(test.str)
			if !slices.Equal(got, test.want) {
				t.Errorf("expected: %v, got: %v", test.want, got)
			}
		})
	}
}

func TestSuperHashsum(t *testing.T) {
	tests := []struct {
		name string
		str  string
		want string
	}{
		{name: "ASCII", str: "hello", want: "6ad7e068b494dbf6cc3b5427f3dd0001b83e12cec380a53add616f3973460efc"},
		{name: "empty", str: "", want: "0fe65296118843d75d9c21873fc00cdc30365ac3771d662252258f597d601a63"},
		{name: "russian", str: "привет", want: "a3d861be0cb5a0679476e9357a7cf86a693ddb126a9ef43321e91149e992b6c4"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := fmt.Sprintf("%x", superHashsum([]rune(test.str)))
			if got != test.want {
				t.Errorf("expected: %v, got: %v", test.want, got)
			}
		})
	}
}
