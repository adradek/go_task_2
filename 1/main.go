// ### Задание 1
// Напишите программу на Go, которая:

// 1. Создает несколько переменных различных типов данных:
// ```
// int (три числа в десятичной, восьмеричной и шеснадцатиричной системах)
// float64
// string
// bool
// complex64
// ```
// 2. Определяет тип каждой переменной и выводит его на экран.
// 3. Преобразует все переменные в строковый тип и объединяет их в одну строку.
// 4. Преобразовать эту строку в срез рун.
//============================ Done =============================
// 5. Захэшировать этот срез рун SHA256, добавив в середину соль "go-2024" и вывести результат.

// * Напишите unit тесты к созданным функциям

// Напишите main функцию, в которой протестируете весь вышеописанный функционал. Выведите результаты на экран.

// Входные числа из пункта 1 могут быть:
// ```
// var numDecimal int = 42           // Десятичная система
// var numOctal int = 052            // Восьмеричная система
// var numHexadecimal int = 0x2A     // Шестнадцатиричная система
// var pi float64 = 3.14             // Тип float64
// var name string = "Golang"         // Тип string
// var isActive bool = true           // Тип bool
// var complexNum complex64 = 1 + 2i  // Тип complex64
// ```

package main

import (
	"fmt"
	"strings"
)

func main() {
	var d, o, h = 100, 0o100, 0x100
	var f float64 = 1.4142
	var s = "string 2048"
	var b = true
	var z complex64 = 1.1 + 2.2i

	for _, v := range []any{d, o, h, f, s, b, z} {
		fmt.Printf("Type: %s, value: %v\n", detectType(v), v)
	}

	container := stringContainer("", d, o, h, f, s, b, z)
	fmt.Printf("String container: %s\n", container)
	fmt.Printf("Slice of runes: %v\n", sliceOfRunes(container))
}

func detectType(arg any) string {
	return fmt.Sprintf("%T", arg)
}

func stringContainer(delimiter string, args ...any) string {
	strValues := make([]string, 0, len(args))
	for _, v := range args {
		strValues = append(strValues, fmt.Sprint(v))
	}
	return strings.Join(strValues, delimiter)
}

func sliceOfRunes(str string) []rune {
	return []rune(str)
}
