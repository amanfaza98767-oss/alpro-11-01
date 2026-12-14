package main

import "fmt"

const NMAX int = 100
type tabInt [NMAX]int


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
			i = i + 1
		}
		temp = A[pass-1]
		A[pass-1] = A[idx]
		A[idx] = temp
		pass = pass + 1
	}
}

func tampilArray(A tabInt, N int) {
	for i := 0; i < N; i++ {
		fmt.Printf("%d ", A[i])
	}
	fmt.Println()
}

func main() {
	var data tabInt
	var n int

	n = 5
	data[0] = 12
	data[1] = 45
	data[2] = 7
	data[3] = 89
	data[4] = 23

	fmt.Print("Array sebelum diurutkan: ")
	tampilArray(data, n)


	mengurutkan(&data, n)

	fmt.Print("Array setelah diurutkan (Descending): ")
	tampilArray(data, n)
}