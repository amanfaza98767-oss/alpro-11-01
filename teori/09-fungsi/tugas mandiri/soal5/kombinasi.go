package main

import "fmt"

func faktorial(n int) int {
	hasil := 1

	for i := 1; i <= n; i++ {
		hasil = hasil * i
	}

	return hasil
}

func kombinasi(x, y int) int {
	var n, r int

	if x >= y {
		n = x
		r = y
	} else {
		n = y
		r = x
	}

	hasil := faktorial(n) / (faktorial(r) * faktorial(n-r))

	return hasil
}

func main() {
	var x, y int

	fmt.Scan(&x, &y)

	hasilX := faktorial(x)
	hasilY := faktorial(y)
	hasilKombinasi := kombinasi(x, y)

	fmt.Println(hasilX, hasilY, hasilKombinasi)
}