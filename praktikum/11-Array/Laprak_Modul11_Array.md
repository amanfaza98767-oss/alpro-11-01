# <h1 align="center">Laporan Praktikum Modul 11 - Array </h1>
<p align="center">Amanullah Risky Maya Sekti - 109092600020 </p>

## Dasar Teori

### A. Konsep Array pada Go
Array dipakai untuk menyimpan banyak data dengan tipe yang sama dalam satu variabel. Di Go, ukuran array sifatnya tetap (fixed size) dan sudah harus ditentukan sejak awal, biasanya pakai konstanta seperti NMAX. Panjangnya tidak bisa diubah saat program jalan. Untuk mengakses isinya, kita pakai indeks mulai dari 0 sampai n-1, di mana n adalah jumlah data yang benar-benar terisi.

### B. Pengiriman Array ke Subprogram (Value vs Pointer)
Secara bawaan, waktu kita kirim array ke fungsi atau prosedur di Go, yang dikirim itu salinannya (pass by value). Jadi kalau cuma mau baca atau hitung data, array bisa langsung dikirim biasa. Tapi kalau subprogram tersebut perlu mengubah isi array aslinya (in/out), array wajib dikirim pakai pointer (*) di parameter dan dipanggil dengan tanda & supaya perubahan langsung terjadi di memori aslinya.

### C. Tipe Bentukan (Struct) dalam Array (Array of Struct)
Kalau datanya punya beberapa atribut dengan tipe berbeda—misalnya buku yang punya kode, judul, jumlah pinjam, dan jumlah halaman—kita bisa menggabungkan struct dengan array. Setiap elemen array nantinya menyimpan satu data struct utuh. Cara ini lebih rapi daripada bikin banyak array terpisah untuk tiap atribut.

### D. Operasi Dasar pada Array
Beberapa operasi yang sering dipakai saat mengolah array antara lain membaca data (bisa pakai batas jumlah n atau berhenti saat ketemu kata kunci/sentinel), menampilkan semua isi array, mencari nilai terbesar/terkecil, menghitung total dan rata-rata, membalik urutan elemen langsung di array yang sama dengan variabel bantu (temp), sampai menghapus elemen dengan cara menggeser data di sebelah kanannya ke kiri.

<!-- Tambahkan poin A, B, C, ... atau sub-topik 1, 2, 3, ... sesuai kebutuhan modul -->

## Guided

### 1. curah.go

```go
package main

import "fmt"

const NMAX int = 9999

type arrReal [NMAX]float64


func bacaData(A *arrReal, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}


func cetakData(A arrReal, n int) {
	for i := 0; i < n; i++ {
		if i == n-1 {
			fmt.Printf("%.1f.\n", A[i])
		} else {
			fmt.Printf("%.1f, ", A[i])
		}
	}
}


func cariMaksMin(A arrReal, n int, iMaks, iMin *int) {
	*iMaks = 0
	*iMin = 0
	for i := 1; i < n; i++ {
		
		if A[i] > A[*iMaks] {
			*iMaks = i
		}
		if A[i] < A[*iMin] {
			*iMin = i
		}
	}
}


func rataRata(A arrReal, n int) float64 {
	var total float64 = 0
	for i := 0; i < n; i++ {
		total += A[i]
	}
	return total / float64(n)
}


func balikData(A *arrReal, n int) {
	var temp float64
	for i := 0; i < n/2; i++ {
		temp = A[i]
		A[i] = A[n-1-i]
		A[n-1-i] = temp
	}
}

func main() {
	var data arrReal
	var n, iMaks, iMin int

	
	fmt.Scan(&n)

	
	if n >= 1 && n <= NMAX {
		
		bacaData(&data, n)

		
		fmt.Print("Data awal: ")
		cetakData(data, n)

		cariMaksMin(data, n, &iMaks, &iMin)
		fmt.Printf("Tertinggi: %.1f (data ke-%d)\n", data[iMaks], iMaks+1)
		fmt.Printf("Terendah: %.1f (data ke-%d)\n", data[iMin], iMin+1)

	
		fmt.Printf("Rata-rata: %.2f\n", rataRata(data, n))

		
		balikData(&data, n)
		fmt.Print("Data setelah dibalik: ")
		cetakData(data, n)
	}
}
```
#### Deskripsi
Program curah.go digunakan untuk membantu merangkum data curah hujan bulanan suatu kota. Melalui program ini, pengguna bisa melihat daftar data curah hujan awal, mengetahui nilai tertinggi dan terendah beserta urutannya, mendapatkan nilai rata-rata curah hujan, serta melihat kembali susunan data tersebut dalam urutan terbalik.

## Unguided

### 1. perpustakaan.go
```go
package main

import "fmt"

const NMAX int = 100

type Buku struct {
	code, title string
	borrowed    int
	pages       int
}

type buku [NMAX]Buku


func bacaData(A *buku, n *int) {
	var code string
	*n = 0

	fmt.Scan(&code)
	for code != "SELESAI" && *n < NMAX {
		A[*n].code = code
		fmt.Scan(&A[*n].title, &A[*n].borrowed, &A[*n].pages)
		*n = *n + 1
		if *n < NMAX {
			fmt.Scan(&code)
		}
	}
}


func cetakData(A buku, n int) {
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %d %d\n", A[i].code, A[i].title, A[i].borrowed, A[i].pages)
	}
}


func hapusBuku(A *buku, n *int, x int) {
	var i int = 0
	for i < *n {
		if A[i].borrowed < x {
			for j := i; j < *n-1; j++ {
				A[j] = A[j+1]
			}
			*n = *n - 1
		} else {
			i = i + 1
		}
	}
}


func totalPinjam(A buku, n int) int {
	var total int = 0
	for i := 0; i < n; i++ {
		total = total + A[i].borrowed
	}
	return total
}


func idxFavorit(A buku, n int) int {
	var idx int = 0
	for i := 1; i < n; i++ {
		if A[i].borrowed > A[idx].borrowed || (A[i].borrowed == A[idx].borrowed && A[i].pages < A[idx].pages) {
			idx = i
		}
	}
	return idx
}

func main() {
	var data buku
	var n, x, fav int

	bacaData(&data, &n)
	fmt.Scan(&x)

	fmt.Println("Data awal:")
	cetakData(data, n)

	hapusBuku(&data, &n, x)

	fmt.Printf("Data setelah penghapusan (peminjaman >= %d):\n", x)
	if n == 0 {
		fmt.Println("Tidak ada buku tersisa")
	} else {
		cetakData(data, n)

		fmt.Printf("Total peminjaman: %d\n", totalPinjam(data, n))

		fav = idxFavorit(data, n)
		fmt.Println("Buku paling sering dipinjam:")
		fmt.Printf("%s %s %d %d\n", data[fav].code, data[fav].title, data[fav].borrowed, data[fav].pages)
	}
}
```
##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](unguided/output.png)


#### Deskripsi
Program perpustakaan.go berguna untuk membantu petugas perpustakaan merapikan dan mengevaluasi data peminjaman buku. Program ini menyaring buku yang kurang diminati berdasarkan batas minimal peminjaman, menampilkan daftar buku yang tersisa, menghitung total peminjaman keseluruhan, serta menentukan buku yang paling sering dipinjam.

## Kesimpulan
Dari praktikum Modul 11 tentang Array di Go ini, ada beberapa hal yang bisa saya simpulkan:

Array di Go memudahkan pengolahan banyak data sekaligus dengan tipe yang sama, termasuk data gabungan seperti struct.

Saat membuat subprogram yang mengubah isi array atau jumlah data aktif (n), parameter pointer (* dan &) wajib dipakai agar perubahannya tidak hilang.

Penghapusan elemen pada array statis dilakukan dengan menggeser elemen setelahnya ke kiri, dan indeks perulangan harus dijaga supaya tidak ada elemen yang terlewat saat terjadi penghapusan beruntun.

## Referensi
The Go Authors. A Tour of Go — Arrays. Diakses pada 18 Desember 2026 melalui https://go.dev/tour/moretypes/6

The Go Authors. The Go Programming Language Specification — Array Types. Diakses pada 18 Desember 2026 melalui https://go.dev/ref/spec#Array_types

The Go Authors. Effective Go — Pointers and Arrays. Diakses pada 18 Desember 2026 melalui https://go.dev/doc/effective_go