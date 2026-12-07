package main

import (
	"testing"
	"time"
)

func TestGenerator(t *testing.T) {
	tests := []struct {
		name       string
		iterations int
		max        int
	}{
		{name: "zero iterations", iterations: 0, max: 2027},
		{name: "one iteration", iterations: 1, max: 2027},
		{name: "multiple iterations", iterations: 10, max: 2027},
		{name: "max one produces zeros", iterations: 10, max: 1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			out := make(chan int)
			done := make(chan struct{})
			go func() {
				defer close(done)
				generator(test.iterations, test.max, out)
			}()

			timer := time.NewTimer(time.Second)
			defer timer.Stop()

			received := 0
			for {
				select {
				case value, ok := <-out:
					if !ok {
						if received != test.iterations {
							t.Errorf("received %d values, want %d", received, test.iterations)
						}

						select {
						case <-done:
						case <-timer.C:
							t.Fatal("generator did not return after closing the channel")
						}
						return
					}

					received++
					if value < 0 || value >= test.max {
						t.Errorf("received %d, want a value in [0, %d)", value, test.max)
					}
				case <-timer.C:
					t.Fatalf("timed out waiting for channel closure; received %d values, want %d", received, test.iterations)
				}
			}
		})
	}
}
