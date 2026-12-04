package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"slices"
)

func main() {
	originalSlice, err := sliceOfRandomInts(10, 0, 100)
	if err != nil {
		log.Fatalf("sliceOfRandomInts returned error: %v", err)
	}
	fmt.Printf("Random slice: %v\n", originalSlice)

	evenValues := sliceExample(originalSlice)
	fmt.Printf("Only even elements: %v\n", evenValues)

	newValue := 777
	appended := addElements(originalSlice, newValue)
	fmt.Printf("With added value (%d): %v\n", newValue, appended)

	copy := copySlice(originalSlice)
	fmt.Println()
	fmt.Printf("Orig slice: %v, copy: %v, equality: %t\n", originalSlice, copy,
		slices.Equal(originalSlice, copy))
	copy[0]++
	fmt.Println("Changing copy slice...")
	fmt.Printf("Orig slice: %v, copy: %v, equality: %t\n", originalSlice, copy,
		slices.Equal(originalSlice, copy))

	fmt.Println()
	fmt.Println("Removing second element...")
	changed, err := removeElement(originalSlice, 1)
	fmt.Printf("Original: %v, edited copy: %v, error: %v\n", originalSlice, changed, err)
}

func sliceOfRandomInts(length, min, max int) ([]int, error) {
	if min > max {
		return nil, fmt.Errorf("<max> argument can't be less than <min>")
	}
	if length < 0 {
		return nil, fmt.Errorf("length must be non-negative")
	}

	result := make([]int, 0, length)
	for i := 0; i < length; i++ {
		result = append(result, min+rand.IntN(max-min+1))
	}
	return result, nil
}

// selecting only even values
func sliceExample(orig []int) []int {
	selected := make([]int, 0, len(orig))
	for _, v := range orig {
		if v&1 == 0 {
			selected = append(selected, v)
		}
	}
	return selected
}

func addElements(orig []int, value int) []int {
	return append(copySlice(orig), value)
}

func copySlice(orig []int) []int {
	return slices.Clone(orig)
}

func removeElement(orig []int, index int) ([]int, error) {
	l := len(orig)
	if index < 0 || index >= l {
		return nil, fmt.Errorf("Index value (%d) is out of the valid range [0; %d)", index, l)
	}

	copy := make([]int, 0, l-1)
	copy = append(copy, orig[:index]...)
	copy = append(copy, orig[index+1:]...)

	return copy, nil
}
