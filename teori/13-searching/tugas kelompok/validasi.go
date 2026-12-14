package main

import "fmt"

const NMAX int = 100

type tabInt [NMAX]int

func validHimpunan(T tabInt, n int) bool {
	var i, j int
	valid := true
	i = 1

	for i < n && valid {
		j = 0
		for j < i && T[j] != T[i] {
			j++
		}
		if j < i {
			valid = false
		}
		i++
	}

	return valid
}

func main() {
	var T tabInt
	var n int

	fmt.Print("Masukkan jumlah elemen (maks 100): ")
	fmt.Scan(&n)

	if n < 0 || n > NMAX {
		fmt.Println("Jumlah elemen tidak valid (harus 0 - 100).")
		return
	}

	if n > 0 {
		fmt.Printf("Masukkan %d bilangan bulat (pisahkan dengan spasi/enter):\n", n)
		for i := 0; i < n; i++ {
			fmt.Scan(&T[i])
		}
	}

	fmt.Printf("Apakah himpunan valid? %v\n", validHimpunan(T, n))
}