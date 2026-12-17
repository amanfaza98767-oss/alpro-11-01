# <h1 align="center">Laporan Praktikum Modul 07 - Percabangan</h1>
<p align="center">Amanullah Risky Maya Sekti - 109092600020 </p>

## Dasar Teori

### A. Insertion Sort
*Insertion Sort* adalah algoritma pengurutan berbasis perbandingan yang bekerja dengan membagi array menjadi dua bagian secara virtual: bagian yang sudah terurut dan bagian yang belum terurut. Algoritma ini mengambil satu elemen dari bagian yang belum terurut, lalu menyisipkannya ke posisi yang tepat pada bagian yang sudah terurut dengan menggeser elemen-elemen yang lebih besar ke kanan. *Insertion Sort* bersifat *in-place* (tidak memerlukan memori tambahan yang besar) dan *stable* (urutan relatif elemen bernilai sama tetap terjaga) dengan kompleksitas waktu $O(n^2)$ pada kasus terburuk serta kompleksitas ruang $O(1)$.

### B. Selection Sort
*Selection Sort* adalah algoritma pengurutan *in-place* berbasis perbandingan yang secara berulang mencari elemen terkecil (untuk pengurutan *ascending*) dari bagian array yang belum terurut, kemudian menukarnya dengan elemen pertama pada bagian yang belum terurut tersebut. Proses ini diulang hingga seluruh elemen berada pada posisi yang benar. *Selection Sort* bersifat tidak stabil (*not stable*), memiliki kompleksitas waktu $O(n^2)$, dan kompleksitas ruang $O(1)$.

### C. Binary Search
*Binary Search* adalah algoritma pencarian pada array yang **sudah terurut** dengan cara membagi ruang pencarian menjadi dua bagian pada setiap langkah. Pencarian menggunakan batas indeks `kiri`, `kanan`, dan titik `tengah = (kiri + kanan) / 2`. Jika nilai tengah sama dengan nilai yang dicari, pencarian berhasil. Jika nilai tengah lebih kecil dari target, pencarian dilanjutkan ke paruh kanan (`kiri = tengah + 1`); sebaliknya, jika lebih besar, pencarian dilanjutkan ke paruh kiri (`kanan = tengah - 1`). Pendekatan ini menurunkan kompleksitas waktu pencarian menjadi $O(\log n)$, jauh lebih efisien dibandingkan *Linear Search* ($O(n)$) pada kumpulan data besar.

<!-- Tambahkan poin A, B, C, ... atau sub-topik 1, 2, 3, ... sesuai kebutuhan modul -->

## Guided

### 1. Urutcari.go

```go
package main

import "fmt"


const MAX int = 9999

type arrInt [MAX]int

func main() {
	var data arrInt
	var n, q, cari, indeks, langkah int

	
	fmt.Scan(&n)
	inputData(&data, n)

	
	insertionSortAsc(&data, n)

	
	printData(data, n)

	
	fmt.Scan(&q)
	for i := 0; i < q; i++ {
		fmt.Scan(&cari)
		indeks = binarySearch(data, n, cari, &langkah)

		if indeks != -1 {
			fmt.Printf("%d ditemukan pada indeks ke-%d (%d langkah)\n", cari, indeks, langkah)
		} else {
			fmt.Printf("%d tidak ditemukan (%d langkah)\n", cari, langkah)
		}
	}
}


func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}


func printData(A arrInt, n int) {
	fmt.Print("Data terurut:")
	for i := 0; i < n; i++ {
		fmt.Printf(" %d", A[i])
	}
	fmt.Println()
}


func insertionSortAsc(A *arrInt, n int) {
	var pass, i, temp int

	
	for pass = 1; pass < n; pass++ {
		temp = A[pass] // Simpan nilai yang akan disisipkan
		i = pass
		
		for i > 0 && A[i-1] > temp {
			A[i] = A[i-1]
			i--
		}
		
		A[i] = temp
	}
}


func binarySearch(A arrInt, n, x int, langkah *int) int {
	var kiri, kanan, tengah, ketemu int

	kiri = 0
	kanan = n - 1
	ketemu = -1
	*langkah = 0 

	
	for kiri <= kanan && ketemu == -1 {
		*langkah++ 
		tengah = (kiri + kanan) / 2

		if A[tengah] == x {
			ketemu = tengah 
		} else if A[tengah] < x {
			kiri = tengah + 1 
		} else {
			kanan = tengah - 1 
		}
	}
	return ketemu
}
```
#### Deskripsi
Program ini menerima n bilangan bulat ke dalam array data, mengurutkannya secara ascending dengan Insertion Sort, lalu menampilkan hasilnya.

## Unguided

### 1. Penonton.go
```go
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
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](unguided/output.png)

#### Deskripsi
Program ini menyimpan data penonton konser (ID, nama, dan nomor kursi) dalam array struct Penonton.

## Kesimpulan
1. Insertion Sort dan Selection Sort bisa mengurutkan data langsung di dalam array (in-place) dengan kompleksitas $O(n^2)$, baik untuk array angka biasa maupun array struct.
2. Di Go, array bersifat pass-by-value, jadi prosedur yang mengubah isi array wajib memakai pointer (*arrInt dan *arrPenonton).
3. Binary Search hanya bisa berjalan pada data yang sudah terurut, tetapi jauh lebih efisien ($O(\log n)$) karena membagi ruang pencarian menjadi dua di setiap langkah.

## Referensi
1. GeeksforGeeks. What is Binary Search Algorithm?. Diakses pada 18 Desember 2026 melalui https://www.geeksforgeeks.org/dsa/what-is-binary-search-algorithm/
2. GeeksforGeeks. How to do binary search step by step?. Diakses pada 18 Desember 2026 melalui https://www.geeksforgeeks.org/dsa/how-to-do-binary-search-step-by-step/
3. The Go Authors. Effective Go — Pointers vs. Values. Diakses pada 18 Desember 2026 melalui https://go.dev/doc/effective_go#pointers_vs_values