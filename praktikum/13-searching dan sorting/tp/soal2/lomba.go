package main

import "fmt"

const NMAX int = 100

type Peserta struct {
	id, nama string
	nilai    int
	durasi   int
}

type TabPeserta [NMAX]Peserta

func selectionSortPeserta(A *TabPeserta, n int) {
	var i, j, idx int
	var temp Peserta

	for i = 0; i < n-1; i++ {
		idx = i
		for j = i + 1; j < n; j++ {
			if A[j].nilai > A[idx].nilai || (A[j].nilai == A[idx].nilai && A[j].durasi < A[idx].durasi) {
				idx = j
			}
		}
		temp = A[i]
		A[i] = A[idx]
		A[idx] = temp
	}
}

func cariID(A TabPeserta, n int, id string) int {
	for i := 0; i < n; i++ {
		if A[i].id == id {
			return i
		}
	}
	return -1
}

func main() {
	var A TabPeserta
	var n, idx int
	var idCari string

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i].id, &A[i].nama, &A[i].nilai, &A[i].durasi)
	}
	fmt.Scan(&idCari)

	selectionSortPeserta(&A, n)

	fmt.Println("Data setelah diurutkan:")
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %d %d\n", A[i].id, A[i].nama, A[i].nilai, A[i].durasi)
	}

	idx = cariID(A, n, idCari)
	if idx != -1 {
		fmt.Printf("Peserta %s (%s) berada di peringkat ke-%d\n", A[idx].id, A[idx].nama, idx+1)
	} else {
		fmt.Printf("Peserta dengan ID %s tidak ditemukan\n", idCari)
	}
}