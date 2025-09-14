package main

import (
	. "fmt"
)

func main() {
	var a int
	Scanln(&a)
	m := map[int]int{}
	for i := 1; i <= a; i++ {
		m[i] = i * i
	}
	Println("Ваш массив \n", m)

}
