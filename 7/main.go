package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
)

// Напишите программу на Go, которая сливает N каналов в один.
// Напишите unit тесты к созданным функциям

func main() {
	channelsAmount := 5
	sendIterations := 3
	bucket := make([](chan int), 0, channelsAmount)

	for i := range channelsAmount {
		id := i + 1
		ch := make(chan int)
		bucket = append(bucket, ch)

		go func(c chan<- int) {
			defer close(c)

			for range sendIterations {
				c <- id*1000 + rand.IntN(100)
			}
		}(ch)
	}

	merged := merge(bucket...)
	for data := range merged {
		fmt.Printf("A value got from merged channed: %d\n", data)
	}
}

func merge(inputs ...chan int) <-chan int {
	output := make(chan int)
	wg := new(sync.WaitGroup)

	for i := range inputs {
		input := inputs[i]
		wg.Go(func() {
			for val := range input {
				output <- val
			}
		})
	}

	go func() {
		defer close(output)
		wg.Wait()
	}()

	return output
}
