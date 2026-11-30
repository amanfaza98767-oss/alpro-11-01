package main

import "fmt"

type tabNilai [100]int

func inputData(t *tabNilai, n *int) {
	var nilai int

	*n = 0

	fmt.Scan(&nilai)

	for nilai >= 0 {
		if *n < 100 {
			t[*n] = nilai
			*n++
		}

		fmt.Scan(&nilai)
	}
}

func tertinggi(t tabNilai, n int) int {
	maks := t[0]

	for i := 1; i < n; i++ {
		if t[i] > maks {
			maks = t[i]
		}
	}

	return maks
}

func main() {
	var A, B tabNilai
	var nA, nB int

	inputData(&A, &nA)
	inputData(&B, &nB)

	if nA > 0 {
		fmt.Println(tertinggi(A, nA))
	}

	if nB > 0 {
		fmt.Println(tertinggi(B, nB))
	}
}