package main

import "fmt"

const NMAX int = 100

type Penonton struct {
	ID         int
	Nama       string
	NomorKursi int
}

type arrPenonton [NMAX]Penonton


func idxGanjilMin(A arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if A[i].NomorKursi%2 != 0 && (idx == -1 || A[i].NomorKursi < A[idx].NomorKursi) {
			idx = i
		}
	}
	return idx
}


func idxGenapMax(A arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if A[i].NomorKursi%2 == 0 && (idx == -1 || A[i].NomorKursi > A[idx].NomorKursi) {
			idx = i
		}
	}
	return idx
}

func cetakPenonton(p Penonton) {
	fmt.Printf("ID: %d | Nama: %s | Kursi: %d\n", p.ID, p.Nama, p.NomorKursi)
}

func main() {
	var A arrPenonton
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i].ID, &A[i].Nama, &A[i].NomorKursi)
	}

	gMin := idxGanjilMin(A, n)
	fmt.Println("=== KURSI GANJIL (NOMOR TERKECIL) ===")
	if gMin != -1 {
		cetakPenonton(A[gMin])
	} else {
		fmt.Println("Tidak ada penonton kursi ganjil")
	}

	gMax := idxGenapMax(A, n)
	fmt.Println("=== KURSI GENAP (NOMOR TERBESAR) ===")
	if gMax != -1 {
		cetakPenonton(A[gMax])
	} else {
		fmt.Println("Tidak ada penonton kursi genap")
	}
}