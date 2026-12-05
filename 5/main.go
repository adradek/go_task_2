package main

import "fmt"

func main() {
	slice1 := []int{65, 3, 58, 678, 64}
	slice2 := []int{64, 2, 3, 43}

	fmt.Printf("slice1: %v\n", slice1)
	fmt.Printf("slice2: %v\n", slice2)
	ok, product := sliceIntersection(slice1, slice2)
	fmt.Printf("intersection product: %v, intersected: %t\n", product, ok)
}

func sliceIntersection(slice1, slice2 []int) (bool, []int) {
	storage := make(map[int]bool)
	for _, n := range slice1 {
		storage[n] = true
	}

	result := make([]int, 0, min(len(slice1), len(slice2)))

	for _, n := range slice2 {
		if storage[n] {
			result = append(result, n)
			storage[n] = false
		}
	}

	return len(result) > 0, result
}
