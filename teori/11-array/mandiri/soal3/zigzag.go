
package main

import "fmt"

type tabInt [128]int

// Procedure untuk mengisi array
func isiArray(A *tabInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

// Procedure untuk membalik array
func reverse(A *tabInt, n int) {
	var temp int

	for i := 0; i < n/2; i++ {
		temp = A[i]
		A[i] = A[n-i-1]
		A[n-i-1] = temp
	}
}

// Function untuk mengecek pola zigzag
func zigzag(A tabInt, n int) bool {
	if n == 1 {
		return true
	}

	if n == 0 {
		return false
	}

	if A[0] == A[1] {
		return false
	}

	naik := A[0] < A[1]

	for i := 1; i < n-1; i++ {
		if naik {
			if A[i] <= A[i+1] {
				return false
			}
		} else {
			if A[i] >= A[i+1] {
				return false
			}
		}

		naik = !naik
	}

	return true
}

func main() {
	var A tabInt
	var n int

	fmt.Scan(&n)

	if n < 1 || n > 128 {
		fmt.Println("Jumlah data tidak valid")
		return
	}

	isiArray(&A, n)

	fmt.Print("Array awal: ")
	for i := 0; i < n; i++ {
		fmt.Print(A[i], " ")
	}
	fmt.Println()

	if zigzag(A, n) {
		fmt.Println("Array memiliki pola zigzag")
	} else {
		fmt.Println("Array tidak memiliki pola zigzag")
	}

	reverse(&A, n)

	fmt.Print("Array setelah reverse: ")
	for i := 0; i < n; i++ {
		fmt.Print(A[i], " ")
	}
	fmt.Println()
}
