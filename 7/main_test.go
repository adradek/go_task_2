package main

import (
	"slices"
	"testing"
	"time"
)

func TestMerge(t *testing.T) {
	tests := []struct {
		name   string
		values [][]int
	}{
		{name: "no inputs"},
		{name: "one closed empty input", values: [][]int{{}}},
		{name: "several closed empty inputs", values: [][]int{{}, {}, {}}},
		{name: "one input", values: [][]int{{1, 2, 3}}},
		{name: "multiple inputs", values: [][]int{{1, 2, 3}, {4}, {5, 6}}},
		{name: "mixed empty and nonempty inputs", values: [][]int{{}, {7, 8}, {}, {9}}},
		{name: "duplicate values and zeros", values: [][]int{{0, 1, 1}, {1, 0}, {0, 2}}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			inputs := make([]chan int, 0, len(test.values))
			var want []int
			for _, values := range test.values {
				input := make(chan int, len(values))
				for _, value := range values {
					input <- value
				}
				close(input)
				inputs = append(inputs, input)
				want = append(want, values...)
			}

			got := collectMerged(t, merge(inputs...))

			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("merged values = %v, want %v", got, want)
			}
		})
	}
}

func TestMergeUnbufferedInputs(t *testing.T) {
	values := [][]int{{10, 11, 12}, {20, 21}, {30, 31, 32, 33}}
	inputs := make([]chan int, 0, len(values))
	var want []int

	for _, source := range values {
		input := make(chan int)
		inputs = append(inputs, input)
		want = append(want, source...)
		go func() {
			defer close(input)
			for _, value := range source {
				input <- value
			}
		}()
	}

	got := collectMerged(t, merge(inputs...))
	for _, source := range values {
		var received []int
		for _, value := range got {
			if slices.Contains(source, value) {
				received = append(received, value)
			}
		}
		if !slices.Equal(received, source) {
			t.Errorf("values from input %v arrived as %v", source, received)
		}
	}

	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("merged values = %v, want %v", got, want)
	}
}

func TestMergeDoesNotBlockOnIdleInput(t *testing.T) {
	idle := make(chan int)
	release := make(chan struct{})
	go func() {
		defer close(idle)
		<-release
		idle <- 99
	}()

	ready := make(chan int, 1)
	expecting := 42
	ready <- expecting
	close(ready)

	output := merge(idle, ready)
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	select {
	case value, ok := <-output:
		if !ok {
			t.Error("output closed while an input was still open")
		} else if value != expecting {
			t.Errorf("first value = %d, want %d", value, expecting)
		}
	case <-timer.C:
		t.Error("merge did not forward a ready value while another input was idle")
	}

	close(release)
	got := collectMerged(t, output)
	if !slices.Equal(got, []int{99}) {
		t.Errorf("remaining values = %v, want [99]", got)
	}
}

func collectMerged(t *testing.T, output <-chan int) []int {
	t.Helper()
	timer := time.NewTimer(time.Second)
	defer timer.Stop()

	var values []int
	for {
		select {
		case value, ok := <-output:
			if !ok {
				return values
			}
			values = append(values, value)
		case <-timer.C:
			t.Fatalf("timed out waiting for output closure; received %v", values)
		}
	}
}
