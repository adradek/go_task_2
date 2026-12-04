package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"slices"
)

// #### Задание 2

// 1. Создайте слайс целых чисел originalSlice, содержащий 10 произвольных значений, которые генерируются случайным
// образом (при каждом запуске должны получаться новые значения)

// 2. Напишите функцию sliceExample, которая принимает слайс и возвращает новый слайс, содержащий только четные числа из исходного слайса.

// 3. Напишите функцию addElements, которая принимает слайс и число. Функция должна добавлять это число в конец слайса и возвращать новый слайс.

// 4. Напишите функцию copySlice, которая принимает слайс и возвращает его копию. Убедитесь, что изменения в оригинальном слайсе не влияют на его копию.

// ------------------------- Done ------------------------

// 5. Напишите функцию removeElement, которая принимает слайс и индекс элемента, который нужно удалить. Функция должна возвращать новый слайс без элемента по указанному индексу.

// 6. Напишите main функцию, в которой протестируете все вышеописанные функции. Выведите результаты на экран.

// * Напишите unit тесты к созданным функциям

// Примечание.
// В качестве originalSlice можно использовать ```originalSlice := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}```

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
