package main

import "fmt"

type unit struct{}

func main() {
	slice1 := []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"}
	slice2 := []string{"banana", "date", "fig"}

	fmt.Printf("base slice: %v\n", slice1)
	fmt.Printf("exclude slice: %v\n", slice2)
	fmt.Printf("base slice - exclude slice: %v\n", sliceDifference(slice1, slice2))
}

func sliceDifference(base, exclude []string) []string {
	storage := make(map[string]unit)
	for _, word := range base {
		storage[word] = unit{}
	}
	for _, excluded := range exclude {
		delete(storage, excluded)
	}

	result := make([]string, 0, len(storage))
	for key := range storage {
		result = append(result, key)
	}
	return result
}
