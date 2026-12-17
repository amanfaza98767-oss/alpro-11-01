package main

import "fmt"

const NMAX = 100

type Penonton struct {
	ID         int
	NomorKursi int
	Nama       string
}

type arrPenonton [NMAX]Penonton

func selectionSortKursi(A *arrPenonton, n int) {
	for i := 0; i < n-1; i++ {
		idxMin := i
		for j := i + 1; j < n; j++ {
			if A[j].NomorKursi < A[idxMin].NomorKursi {
				idxMin = j
			}
		}
		if idxMin != i {
			A[i], A[idxMin] = A[idxMin], A[i]
		}
	}
}

func cariKursi(A arrPenonton, n, k int) int {
	kiri := 0
	kanan := n - 1
	for kiri <= kanan {
		tengah := (kiri + kanan) / 2
		if A[tengah].NomorKursi == k {
			return tengah
		} else if A[tengah].NomorKursi < k {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return -1
}

func main() {
	var data arrPenonton
	var n, q, kursiDicari int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&data[i].ID, &data[i].Nama, &data[i].NomorKursi)
	}

	selectionSortKursi(&data, n)

	fmt.Println("=== DAFTAR PENONTON (URUT NOMOR KURSI) ===")
	for i := 0; i < n; i++ {
		fmt.Printf("Kursi %d: %s (ID %d)\n", data[i].NomorKursi, data[i].Nama, data[i].ID)
	}

	fmt.Println("=== HASIL PENCARIAN ===")
	fmt.Scan(&q)
	for i := 0; i < q; i++ {
		fmt.Scan(&kursiDicari)
		idx := cariKursi(data, n, kursiDicari)
		if idx != -1 {
			fmt.Printf("Kursi %d ditempati %s\n", kursiDicari, data[idx].Nama)
		} else {
			fmt.Printf("Kursi %d kosong\n", kursiDicari)
		}
	}
}