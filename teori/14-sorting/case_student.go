package main

import "fmt"

const nMAX int = 1000

type tabInt [nMAX]int

func mengurutkan(A *tabInt, N int) {
	var pass, idx, i, temp int
	pass = 1
	for pass <= N-1 {
		idx = pass - 1
		i = pass
		for i < N {
			if A[idx] < A[i] {
				idx = i
			}
			i++
		}
		temp = A[pass-1]
		A[pass-1] = A[idx]
		A[idx] = temp
		pass++
	}
}

func tampilkanArray(A tabInt, N int) {
	var i int
	i = 0
	for i < N {
		fmt.Print(A[i], " ")
		i++
	}
	fmt.Println()
}

func main() {
	var A tabInt
	var N int
	fmt.Scan(&N)
	for i := 0; i < N; i++ {
		fmt.Scan(&A[i])
	}
	tampilkanArray(A, N)
	mengurutkan(&A, N)
	tampilkanArray(A, N)
}