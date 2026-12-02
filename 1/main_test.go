package main

import "testing"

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
