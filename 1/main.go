package main

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"unicode/utf8"
)

const salt = "go-2026"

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
	runes := sliceOfRunes(container)
	fmt.Printf("String container: %s\n", container)
	fmt.Printf("Slice of runes: %v\n", runes)
	fmt.Printf("Sha256: %x\n", superHashsum(runes))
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

func superHashsum(original []rune) [32]byte {
	l := len(original)
	withSalt := make([]rune, 0, l+utf8.RuneCountInString(salt))
	withSalt = append(withSalt, original[:l/2]...)
	withSalt = append(withSalt, []rune(salt)...)
	withSalt = append(withSalt, original[l/2:]...)

	return sha256.Sum256([]byte(string(withSalt)))
}
