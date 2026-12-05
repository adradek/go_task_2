package main

import (
	"fmt"
	"maps"
)

// #### Задание 3

// Реализуйте структуру данных StringIntMap, которая будет использоваться для хранения пар "строка - целое число". Ваша
// структура должна поддерживать следующие операции:

// 1. Добавление элемента: Метод Add(key string, value int), который добавляет новую пару "ключ-значение" в карту.

// 2. Удаление элемента: Метод Remove(key string), который удаляет элемент по ключу из карты.

// 3. Копирование карты: Метод Copy() map[string]int, который возвращает новую карту, содержащую все элементы текущей карты.

// 4. Проверка наличия ключа: Метод Exists(key string) bool, который проверяет, существует ли ключ в карте.

// 5. Получение значения: Метод Get(key string) (int, bool), который возвращает значение по ключу и булевый флаг, указывающий на успешность операции.

// * Напишите unit тесты к созданным функциям

type StringIntMap struct {
	storage map[string]int
}

func (x *StringIntMap) Get(key string) (value int, ok bool) {
	value, ok = x.storage[key]
	return
}

func (x *StringIntMap) Add(key string, val int) {
	if x.storage == nil {
		x.storage = make(map[string]int)
	}
	x.storage[key] = val
}

func (x *StringIntMap) Remove(key string) {
	delete(x.storage, key)
}

func (x *StringIntMap) Copy() map[string]int {
	return maps.Clone(x.storage)
}

func main() {
	p := new(StringIntMap)
	p.Add("hello", 0)

	fmt.Printf("My new struct: %v\n", p.storage)
}
