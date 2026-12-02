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
//============================done=============================
// 3. Преобразует все переменные в строковый тип и объединяет их в одну строку.
// 4. Преобразовать эту строку в срез рун.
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

import "fmt"

func main() {
	var d, o, h = 100, 0o100, 0x100
	var f float64 = 1024.0
	var s = "string 2048"
	var b = true
	var z complex64 = 1.1 + 2.2i

	// fmt.Println(d, o, h, f, s, b, z)
	detectType(d)
	detectType(o)
	detectType(h)
	detectType(f)
	detectType(s)
	detectType(b)
	detectType(z)
}

func detectType(arg any) {
	// Решил не ограничиваться таким подходом, потому что нельзя сказать
	// что здесь определяется тип
	// fmt.Printf("Var of type %T has value %v", arg, arg)

	switch arg := arg.(type) {
	default:
		fmt.Printf("unexpected type %T\n", arg)
	case bool:
		fmt.Printf("Type: bool, value: %t\n", arg)
	case int:
		fmt.Printf("Type: int, value: %d\n", arg)
	case float64:
		fmt.Printf("Type: float64, value: %g\n", arg)
	case string:
		fmt.Printf("Type: string, value: %q\n", arg)
	case complex64:
		fmt.Printf("Type: complex64, value: %v\n", arg)
	}
}
