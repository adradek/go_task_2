package main

import (
	"fmt"
	"math/rand/v2"
)

// ---

// #### Задание 6

// Напишите генератор случайных чисел используя небуфферизированный канал.

// * Напишите unit тесты к созданным функциям

// ---

func main() {
	ch := make(chan (int))
	go generator(10, 2027, ch)

	cnt := 0
	for x := range ch {
		fmt.Printf("#%d: %d\n", cnt, x)
		cnt++
	}
}

func generator(iterations int, max int, out chan<- int) {
	defer close(out)
	for i := 0; i < iterations; i++ {
		out <- rand.IntN(max)
	}
}
