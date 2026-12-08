package main

import (
	"slices"
	"testing"
	"testing/synctest"
)

func TestCubeConveyor(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		values := []uint8{0, 2, 3, 255}
		numbers := make(chan uint8)
		cubes := cubeConveyor(numbers)

		got := make([]float64, 0, len(values))
		wait := []float64{0, 8, 27, 16581375}

		for _, val := range values {
			numbers <- val
			got = append(got, <-cubes)
		}

		close(numbers)

		if !slices.Equal(wait, got) {
			t.Errorf("Expected: %v, got: %v", wait, got)
		}
		if extra, ok := <-cubes; ok {
			t.Fatalf("got extra cube %v after closing input", extra)
		}
	})
}

func TestCubeConveyorEmptyInput(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		numbers := make(chan uint8)
		close(numbers)
		cubes := cubeConveyor(numbers)

		if extra, ok := <-cubes; ok {
			t.Fatalf("got unexpected cube %v", extra)
		}
	})
}
