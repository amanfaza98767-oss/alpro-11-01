package main

import "fmt"

func minimun(T []int) int {
	min := T[0]
	for _, v := range T[1:] {
		if v < min {
			min = v
		}
	}
	return min
}

func main() {
	data := []int{42, 17, 89, 5, 23}

	if len(data) >= 1 {
		hasil := minimun(data)
		fmt.Println("Nilai minimum: ", hasil)
	} else {
		fmt.Println("Array kosong")
	}
}
