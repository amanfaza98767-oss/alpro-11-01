# <h1 align="center">Tugas Pendahuluan Modul 12 - Nilai Ekstrem </h1>
<p align="center">Amanullah Risky Maya Sekti - 109092600020</p>

### 10. digitpuluhan.go

```go
package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func idxPuluhanMax(A arrInt, n int) int {
	idxMax := 0
	for i := 1; i < n; i++ {
		if puluhan(A[i]) > puluhan(A[idxMax]) ||
			(puluhan(A[i]) == puluhan(A[idxMax]) && A[i] > A[idxMax]) {
			idxMax = i
		}
	}
	return idxMax
}

func idxPuluhanMin(A arrInt, n int) int {
	idxMin := 0
	for i := 1; i < n; i++ {
		if puluhan(A[i]) < puluhan(A[idxMin]) ||
			(puluhan(A[i]) == puluhan(A[idxMin]) && A[i] < A[idxMin]) {
			idxMin = i
		}
	}
	return idxMin
}

func main() {
	var A arrInt
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}

	idxMax := idxPuluhanMax(A, n)
	idxMin := idxPuluhanMin(A, n)

	fmt.Println("Digit puluhan terbesar:", A[idxMax])
	fmt.Println("Digit puluhan terkecil:", A[idxMin])
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](tp/soal1/output.png)


#### Deskripsi
Program ini bertujuan untuk mencari bilangan dengan digit puluhan (digit kedua dari kanan) terbesar dan terkecil dari sekumpulan bilangan bulat positif yang disimpan dalam array `arrInt` berkapasitas 100 elemen.

### 2. lomba.go
```go
package main

import "fmt"

const NMAX int = 100

type Peserta struct {
	id     string
	nama   string
	nilai  int
	durasi int
}

type TabPeserta [NMAX]Peserta

func idxTerbaik(T TabPeserta, n int) int {
	idxMax := 0
	for i := 1; i < n; i++ {
		if T[i].nilai > T[idxMax].nilai ||
			(T[i].nilai == T[idxMax].nilai && T[i].durasi < T[idxMax].durasi) {
			idxMax = i
		}
	}
	return idxMax
}

func idxTerendah(T TabPeserta, n int) int {
	idxMin := 0
	for i := 1; i < n; i++ {
		if T[i].nilai < T[idxMin].nilai ||
			(T[i].nilai == T[idxMin].nilai && T[i].durasi > T[idxMin].durasi) {
			idxMin = i
		}
	}
	return idxMin
}

func diAtasRata(T TabPeserta, n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].nilai
	}
	rata := float64(total) / float64(n)

	jumlah := 0
	for i := 0; i < n; i++ {
		if float64(T[i].nilai) > rata {
			jumlah++
		}
	}
	return jumlah
}

func main() {
	var T TabPeserta
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
	}

	best := idxTerbaik(T, n)
	worst := idxTerendah(T, n)
	above := diAtasRata(T, n)

	fmt.Println("Peserta terbaik:")
	fmt.Println(T[best].id, T[best].nama, T[best].nilai, T[best].durasi)
	fmt.Println("Peserta dengan nilai terendah:")
	fmt.Println(T[worst].id, T[worst].nama, T[worst].nilai, T[worst].durasi)
	fmt.Println("Jumlah peserta di atas rata-rata:", above)
}
```
##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](tp/soal2/output.png)


#### Deskripsi
Program ini mengelola data peserta lomba coding yang terdiri dari `id`, `nama`, `nilai`, dan `durasi` (dalam menit) menggunakan `struct Peserta` yang disimpan dalam array `TabPeserta` berkapasitas `NMAX` (100). Penyelesaian dilakukan secara linear scan tanpa mengurutkan data (*sorting*).

## Kesimpulan
Pencarian nilai ekstrem (maksimum dan minimum) pada array bisa dilakukan dengan penelusuran linear tanpa perlu mengurutkan data terlebih dahulu. Kalau ada lebih dari satu data dengan nilai utama yang sama, kita cukup menambahkan kondisi pembanding kedua (*tie-breaker*) di dalam percabangan—seperti membandingkan nilai aslinya saat digit puluhan sama pada `digitpuluhan.go`, atau membandingkan durasi pengerjaan saat nilai tes sama pada `lomba.go`. Selain itu, mengembalikan indeksnya jauh lebih praktis karena kita bisa langsung mengakses semua atribut data terkait (seperti `id`, `nama`, `nilai`, dan `durasi`), dan saat menghitung rata-rata sebaiknya pakai `float64` supaya hasil perbandingannya tetap akurat.