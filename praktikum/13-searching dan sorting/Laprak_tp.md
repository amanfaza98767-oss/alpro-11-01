# <h1 align="center">Tugas Pendahuluan Modul 07 - Percabangan</h1>
<p align="center">Amanullah Risky Maya Sekti - 109092600020</p>

### 1. Digitpuluhan.go
```go
package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func insertionSortPuluhan(A *arrInt, n int) {
	var i, j, temp int
	for i = 1; i < n; i++ {
		temp = A[i]
		j = i - 1
		for j >= 0 && (puluhan(A[j]) > puluhan(temp) || (puluhan(A[j]) == puluhan(temp) && A[j] > temp)) {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = temp
	}
}

func cariPuluhan(A arrInt, n, d int) {
	ditemukan := false
	for i := 0; i < n; i++ {
		if puluhan(A[i]) == d {
			if ditemukan {
				fmt.Print(" ")
			}
			fmt.Print(A[i])
			ditemukan = true
		}
	}
	if !ditemukan {
		fmt.Print("tidak ada")
	}
	fmt.Println()
}

func main() {
	var A arrInt
	var n, d int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
	fmt.Scan(&d)

	insertionSortPuluhan(&A, n)

	fmt.Print("Data setelah sorting:")
	for i := 0; i < n; i++ {
		fmt.Printf(" %d", A[i])
	}
	fmt.Println()

	fmt.Printf("Bilangan dengan digit puluhan %d: ", d)
	cariPuluhan(A, n, d)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](tp/soal1/output.png)


#### Deskripsi
Program ini mengolah kumpulan bilangan bulat positif dalam array `arrInt` berkapasitas 100 dengan mengambil digit puluhan setiap elemen melalui fungsi `puluhan`. Data diurutkan secara *ascending* berdasarkan digit puluhan dan nilai aslinya menggunakan *Insertion Sort* (`insertionSortPuluhan`), lalu dicari seluruh bilangan dengan digit puluhan `D` secara *Sequential Search* (`cariPuluhan`).

### 2. lomba.go
```go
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
```
##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](tp//soal2/output.png)


#### Deskripsi
#### Deskripsi
Program ini mengelola data peserta lomba coding yang terdiri dari `id`, `nama`, `nilai`, dan `durasi` (dalam menit) menggunakan `struct Peserta` yang disimpan dalam array `TabPeserta` berkapasitas `NMAX` (100). Data diurutkan secara *descending* berdasarkan `nilai` dan *ascending* berdasarkan `durasi` menggunakan *Selection Sort* (`selectionSortPeserta`), lalu dicari peringkat peserta berdasarkan ID menggunakan *Sequential Search* (`cariID`).

## Kesimpulan
Dari pengerjaan Tugas Pendahuluan Modul 14 ini, dapat disimpulkan bahwa algoritma sorting (Insertion Sort dan Selection Sort) dapat dimodifikasi untuk mendukung pengurutan multi-kriteria (kriteria utama dan tie-breaker) baik pada tipe data array primitif maupun array of struct. Penggunaan Sequential Search juga efektif diterapkan setelah proses pengurutan untuk mencari seluruh data yang memenuhi kriteria tertentu (seperti kesamaan digit puluhan) maupun untuk menemukan satu data spesifik beserta peringkatnya berdasarkan ID unik.
