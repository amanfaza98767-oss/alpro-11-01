package main

import "fmt"

type titik struct {
	x, y float64
}

func tengah(P1, P2 titik) titik {
	var T titik

	T.x = (P1.x + P2.x) / 2
	T.y = (P1.y + P2.y) / 2

	return T
}

func main() {
	var P1, P2, T titik

	fmt.Scan(&P1.x, &P1.y)
	fmt.Scan(&P2.x, &P2.y)

	T = tengah(P1, P2)

	fmt.Println(T.x, T.y)
}