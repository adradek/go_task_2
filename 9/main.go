package main

import (
	"fmt"
)

// #### Задание 9

// Сделать конвейер чисел
// Даны два канала:
//
// В первый пишутся числа типа uint8. Нужно, чтобы числа читались из первого канала
// по мере поступления, затем эти числа должны преобразовываться в float64 и
// возводиться в куб и результат записывался во второй канал.

// Напишите main функцию, в которой протестируете весь вышеописанный функционал.
// Выведите результаты на экран.

// * Напишите unit тесты к созданным функциям

func main() {
	numbers := make(chan uint8)
	cubes := cubeConveyor(numbers)

	for _, num := range []uint8{0, 1, 2, 3, 4, 5, 6, 10} {
		numbers <- num
		fmt.Printf("The cube of %d = %f\n", num, <-cubes)
	}
	close(numbers)
	if _, ok := <-cubes; !ok {
		fmt.Println("Conveyor output closed")
	}

	fmt.Println("Closing main")
}

func cubeConveyor(input <-chan uint8) <-chan float64 {
	output := make(chan float64)

	go func() {
		defer close(output)

		for x := range input {
			v := float64(x)
			output <- v * v * v
		}
	}()

	return output
}
