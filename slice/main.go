package main

import (
	. "fmt"
	"strings"
)

func main() {
	var s string
	Println("Введите последовательность чисел через запятую : ")
	Scanln(&s)
	b := strings.Split(s, ",")
	Println(b)
	Println(b[1:2])
}
