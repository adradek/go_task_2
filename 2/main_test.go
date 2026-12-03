package main

import "testing"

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
