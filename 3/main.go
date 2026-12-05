package main

import (
	"fmt"
	"maps"
)

type StringIntMap struct {
	storage map[string]int
}

func (x *StringIntMap) Get(key string) (value int, ok bool) {
	value, ok = x.storage[key]
	return
}

func (x *StringIntMap) Exists(key string) bool {
	_, ok := x.Get(key)
	return ok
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
