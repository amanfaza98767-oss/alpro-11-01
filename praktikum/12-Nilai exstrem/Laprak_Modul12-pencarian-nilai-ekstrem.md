# <h1 align="center">Laporan Praktikum Modul 12 - Nilai Eksterem</h1>
<p align="center">Amanullah Risky Maya Sekti - 109092600020 </p>

## Dasar Teori

### A. Konsep Pencarian Nilai Ekstrem (Minimum dan Maksimum)
Nilai ekstrem merupakan nilai terkecil (*minimum*) atau nilai terbesar (*maximum*) dari suatu himpunan data. Pada pemrograman berbasis *array*, pencarian nilai ekstrem umumnya dilakukan menggunakan teknik **penelusuran beruntun (*linear scan*)** dari awal hingga akhir elemen tanpa perlu mengurutkan data terlebih dahulu (*sorting*). Algoritma ini bekerja dengan kompleksitas waktu $O(n)$, karena setiap elemen array hanya diperiksa satu kali.

### B. Penyimpanan Nilai vs Penyimpanan Indeks
Dalam pencarian nilai ekstrem pada bahasa Go, terdapat dua pendekatan yang umum digunakan:
1. **Menyimpan nilai ekstrem secara langsung**, cocok apabila program hanya membutuhkan nilainya saja.
2. **Menyimpan indeks elemen ekstrem**, sangat disarankan ketika program juga membutuhkan posisi data tersebut atau ketika data berupa tipe bentukan (*struct*) yang memiliki beberapa atribut (seperti `ID`, `Nama`, dan `NomorKursi`).

Untuk kasus pencarian nilai ekstrem yang memiliki **syarat tertentu** (misalnya hanya mencari pada bilangan ganjil, genap, atau lebih besar dari nilai minimum), variabel indeks diinisialisasi dengan nilai sentinel `-1` sebagai penanda bahwa belum ada elemen yang memenuhi syarat.

### C. Penerapan Array, Struct, dan Pointer di Bahasa Go
Bahasa Go mendukung penggunaan *array* berukuran tetap (`[N]tipeData`) serta tipe data bentukan (`struct`) untuk mengelompokkan beberapa atribut yang berbeda dalam satu entitas. Selain itu, Go menerapkan mekanisme *pass-by-value* secara bawaan. Apabila sebuah fungsi/prosedur perlu mengubah isi variabel asli (seperti pada `inputData`, `keduaTerkecil`, dan `keduaTerbesar`), digunakan parameter bertipe **pointer** (`*`) agar perubahan nilai di dalam fungsi langsung memengaruhi variabel di fungsi `main`.

<!-- Tambahkan poin A, B, C, ... atau sub-topik 1, 2, 3, ... sesuai kebutuhan modul -->

## Guided

### 1. Minmax.go

```go
package main

import "fmt"

const MAX = 9999

type arrInt [MAX]int

func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func printData(A arrInt, n int) {
	fmt.Println("Data:")
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(A[i])
	}
	fmt.Println()
}

func idxMin(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] < A[idx] {
			idx = i
		}
	}
	return idx
}

func idxMax(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] > A[idx] {
			idx = i
		}
	}
	return idx
}

func keduaTerkecil(A arrInt, n int, min int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] > min {
			if !*ada || A[i] < *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func keduaTerbesar(A arrInt, n int, maks int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] < maks {
			if !*ada || A[i] > *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func main() {
	var n int
	var A arrInt

	fmt.Scan(&n)
	if n < 1 || n > MAX {
		return
	}

	inputData(&A, n)
	printData(A, n)

	minIdx := idxMin(A, n)
	maxIdx := idxMax(A, n)
	minVal := A[minIdx]
	maxVal := A[maxIdx]

	fmt.Printf("Nilai terkecil: %d (indeks ke-%d)\n", minVal, minIdx)
	fmt.Printf("Nilai terbesar: %d (indeks ke-%d)\n", maxVal, maxIdx)

	var adaKeduaMin, adaKeduaMax bool
	var keduaMin, keduaMax int

	keduaTerkecil(A, n, minVal, &adaKeduaMin, &keduaMin)
	if adaKeduaMin {
		fmt.Printf("Terkecil kedua: %d\n", keduaMin)
	} else {
		fmt.Println("Terkecil kedua: tidak ada")
	}

	keduaTerbesar(A, n, maxVal, &adaKeduaMax, &keduaMax)
	if adaKeduaMax {
		fmt.Printf("Terbesar kedua: %d\n", keduaMax)
	} else {
		fmt.Println("Terbesar kedua: tidak ada")
	}
}
```
#### Deskripsi
Program ini bertujuan untuk mencari nilai terkecil, nilai terbesar beserta indeks kemunculan pertamanya, serta nilai terkecil kedua dan terbesar kedua dari $N$ bilangan bulat dalam sebuah *array* tanpa melakukan pengurutan (*sorting*).

## Unguided

### 1. penonton.go
```go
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
```
##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](unguided/output.png)

#### Deskripsi
Program ini digunakan untuk membantu panitia konser menentukan dua penonton yang dipanggil masuk pertama kali berdasarkan aturan nomor kursi: penonton kursi **ganjil** dengan nomor kursi terkecil dan penonton kursi **genap** dengan nomor kursi terbesar.

## Kesimpulan
1. Pencarian nilai ekstrem (*minimum* dan *maksimum*) pada *array* dapat dilakukan secara efisien dalam satu kali penelusuran tanpa perlu mengurutkan data terlebih dahulu.
2. Menyimpan **indeks** elemen ekstrem lebih fleksibel daripada hanya menyimpan nilainya, terutama ketika program perlu mengetahui posisi elemen atau menampilkan atribut lain dari sebuah `struct`.
3. Penggunaan nilai sentinel (`idx := -1`) atau penanda boolean (`ada := false`) sangat penting pada pencarian nilai ekstrem bersyarat (seperti nilai ekstrem kedua atau pemisahan ganjil/genap) untuk mencegah kesalahan akses data ketika tidak ada elemen yang memenuhi kondisi.

## Referensi

1. The Go Authors. A Tour of Go — Structs. Diakses pada 18 Desember 2026 melalui https://go.dev/tour/moretypes/2
2. The Go Authors. A Tour of Go — Arrays. Diakses pada 18 Desember 2026 melalui https://go.dev/tour/moretypes/6
3. The Go Authors. A Tour of Go — Pointers. Diakses pada 18 Desember 2026 melalui https://go.dev/tour/moretypes/1
4. The Go Authors. The Go Programming Language Specification — Array Types. Diakses pada 18 Desember 2026 melalui https://go.dev/ref/spec#Array_types
5. The Go Authors. Effective Go — Pointers vs. Values. Diakses pada 18 Desember 2026 melalui https://go.dev/doc/effective_go#pointers_vs_values
