package main

import "fmt"

const NMAX int = 90

type tabfibonacci [NMAX]int

func Fibonacci(A *tabfibonacci, n int) {
	if n >= 1 {
		A[0] = 0
	}
	if n >= 2 {
		A[1] = 1
	}
	for i := 2; i < n; i++ {
		A[i] = A[i-1] + A[i-2]
	}

}

func binarysearch(A tabfibonacci, n, x int) bool {
	kiri := 0
	kanan := n - 1

	for kiri <= kanan {
		tengah := (kiri + kanan) / 2
		if A[tengah] == x {
			return true
		} else if A[tengah] < x {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return false
}

func main() {
	var n, x int
	var fibonacci tabfibonacci

	fmt.Scan(&n, &x)

	Fibonacci (&fibonacci, n)

	fmt.Print("deret fibonacci: ")
	for i := 0; i < n; i++ {
		fmt.Printf(" %d", fibonacci[i])
	}
	fmt.Println()

	if binarysearch(fibonacci, n, x){
		fmt.Printf("angka %d ditemukan\n", x)
	} else {
		fmt.Printf("angka %d tidak ditemukan\n", x)
	}

}