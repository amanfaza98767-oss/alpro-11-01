package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func idxPuluhanMax(A arrInt, n int) int {
	idxMax := 0
	for i := 1; i < n; i++ {
		if puluhan(A[i]) > puluhan(A[idxMax]) ||
			(puluhan(A[i]) == puluhan(A[idxMax]) && A[i] > A[idxMax]) {
			idxMax = i
		}
	}
	return idxMax
}

func idxPuluhanMin(A arrInt, n int) int {
	idxMin := 0
	for i := 1; i < n; i++ {
		if puluhan(A[i]) < puluhan(A[idxMin]) ||
			(puluhan(A[i]) == puluhan(A[idxMin]) && A[i] < A[idxMin]) {
			idxMin = i
		}
	}
	return idxMin
}

func main() {
	var A arrInt
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}

	idxMax := idxPuluhanMax(A, n)
	idxMin := idxPuluhanMin(A, n)

	fmt.Println("Digit puluhan terbesar:", A[idxMax])
	fmt.Println("Digit puluhan terkecil:", A[idxMin])
}