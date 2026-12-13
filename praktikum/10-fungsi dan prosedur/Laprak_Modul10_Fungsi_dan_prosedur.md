# <h1 align="center">Laporan Praktikum Modul 10 - Fungsi </h1>
<p align="center">Amanullah Risky Maya Sekti - 109092600020 </p>

## Dasar Teori

### A. Konsep Subprogram dan Modularitas
Dalam pemrograman terstruktur, subprogram digunakan untuk memecah program besar menjadi bagian-bagian kecil yang memiliki tugas spesifik (*modular programming*). Pendekatan ini meningkatkan keterbacaan kode (*readability*), mempermudah proses pencarian kesalahan (*debugging*), serta memungkinkan penggunaan ulang blok kode (*reusability*) tanpa harus menulis ulang instruksi yang sama.

### B. Fungsi (*Function*) pada Go
Fungsi adalah subprogram yang mengolah masukan berupa parameter dan mengembalikan sebuah nilai balik (*return value*) bertipe tertentu kepada pemanggilnya. Pada bahasa Go, fungsi dideklarasikan menggunakan kata kunci `func` diikuti nama fungsi, daftar parameter beserta tipe datanya, serta tipe data nilai kembalian, lalu diakhiri pernyataan `return` di dalam blok fungsinya.

### C. Prosedur (*Procedure*) dan Parameter Pointer pada Go
Berbeda dengan bahasa pemrograman prosedural klasik yang memisahkan sintaks fungsi dan prosedur, bahasa Go merepresentasikan prosedur sebagai fungsi yang tidak memiliki tipe nilai kembalian (*void*). Karena Go secara bawaan menerapkan pengiriman parameter secara nilai (*pass by value*), perubahan data pada parameter keluaran (*out*) atau masukan/keluaran (*in/out*) dilakukan dengan mekanisme **pointer** (`*` untuk mendeklarasikan tipe pointer dan mengakses nilainya, serta `&` untuk mengirimkan alamat memori variabel).

### D. Tipe Bentukan (*Struct*) dan Larik (*Array*) sebagai Parameter
Tipe data bentukan (`struct`) digunakan untuk mengelompokkan beberapa variabel dengan tipe data yang beragam ke dalam satu kesatuan entitas, sedangkan larik (`array`) menyimpan kumpulan elemen bertipe sama secara berurutan berdasarkan indeks. Keduanya dapat dikirimkan ke dalam fungsi maupun prosedur sebagai parameter masukan (*by value*) untuk pembacaan data, atau sebagai pointer untuk memodifikasi isi elemen secara langsung di memori.

<!-- Tambahkan poin A, B, C, ... atau sub-topik 1, 2, 3, ... sesuai kebutuhan modul -->

## Guided

## Fungsi

### 1. player.go

```go
package main

import "fmt"

const NMAX int = 999

type player struct {
	nickname string
	score    int
}

type tabPlayer [NMAX]player

func rataRata(T tabPlayer, n int) float64 {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].score
	}
	return float64(total) / float64(n)
}

func idxTertinggi(T tabPlayer, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].score > T[idx].score {
			idx = i
		}
	}
	return idx
}

func hitungDiAtas(T tabPlayer, n int, batas float64) int {
	count := 0
	for i := 0; i < n; i++ {
		if float64(T[i].score) > batas {
			count++
		}
	}
	return count
}

func main() {
	var T tabPlayer
	var n int
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].nickname, &T[i].score)
	}

	avg := rataRata(T, n)
	best := idxTertinggi(T, n)
	di := hitungDiAtas(T, n, avg)

	fmt.Printf("Rata-rata skor: %.2f\n", avg)
	fmt.Printf("Player terbaik: %s (%d)\n", T[best].nickname, T[best].score)
	fmt.Printf("Jumlah player di atas rata-rata: %d\n", di)
}
```
#### Deskripsi
Program ini digunakan untuk mengolah data skor pemain dalam sebuah turnamen menggunakan tipe bentukan `player` (`nickname` dan `score`) yang disimpan di dalam array statis `tabPlayer`. Setelah membaca jumlah pemain `n` beserta data masing-masing pemain, program memanggil tiga fungsi terpisah: `rataRata` untuk menghitung rata-rata skor bertipe `float64`, `idxTertinggi` untuk mencari indeks pemain dengan skor tertinggi (mempertahankan kemunculan pertama jika ada nilai seri), serta `hitungDiAtas` untuk menghitung banyaknya pemain yang memiliki skor di atas nilai rata-rata.

## Prosedur

### 1. sapi.go

```go
package main

import "fmt"

const NMAX = 10000

type Arr [NMAX]int

func mengisiSapi(T *Arr, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i])
	}
}

func geserKanan(T *Arr, n int) {
	var temp int = T[n-1]

	for i := n - 1; i > 0; i-- {
		T[i] = T[i-1]
	}
	T[0] = temp
}

func cetak(T Arr, n int) {
	for i := 0; i < n; i++ {
		fmt.Print(T[i], " ")
	}
	fmt.Println()
}

func main() {
	var n, k int
	fmt.Scan(&n, &k)

	var T Arr
	mengisiSapi(&T, n)

	k = k % n

	for i := 0; i < k; i++ {
		geserKanan(&T, n)

	}

	cetak(T, n)
}

```
#### Deskripsi
Program ini mensimulasikan pergeseran posisi sapi dalam `n` kandang selama `k` hari menggunakan tiga prosedur. Prosedur `mengisiSapi` menerima parameter pointer `*Arr` untuk mengisi nomor sapi ke dalam array. Untuk mengoptimalkan jumlah pergeseran apabila nilai `k` sangat besar, program menghitung sisa pembagian `k = k % n` karena setiap `n` kali pergeseran akan mengembalikan posisi sapi ke susunan awal. Prosedur `geserKanan` kemudian dipanggil sebanyak `k` kali untuk memindahkan elemen terakhir `T[n-1]` ke indeks awal `T[0]` sambil menggeser elemen lainnya satu langkah ke kanan, lalu prosedur `cetak` menampilkan susunan akhir sapi.

## Unguided

## Fungsi

### 1. gempa.go
```go
package main

import "fmt"

const NMAX int = 999

type gempa struct {
	nama      string
	tahun     int
	magnitudo float64
}

type tabGempa [NMAX]gempa

func kategori(m float64) string {
	if m < 4.0 {
		return "Minor"
	} else if m < 6.0 {
		return "Sedang"
	} else if m < 7.0 {
		return "Kuat"
	} else {
		return "Besar"
	}
}

func rataMagnitudo(T tabGempa, n int) float64 {
	var total float64 = 0
	for i := 0; i < n; i++ {
		total += T[i].magnitudo
	}
	if n == 0 {
		return 0
	}
	return total / float64(n)
}

func idxTerkuat(T tabGempa, n int) int {
	maxIdx := 0
	for i := 1; i < n; i++ {
		if T[i].magnitudo > T[maxIdx].magnitudo {
			maxIdx = i
		}
	}
	return maxIdx
}

func hitungKategori(T tabGempa, n int, k string) int {
	count := 0
	for i := 0; i < n; i++ {
		if kategori(T[i].magnitudo) == k {
			count++
		}
	}
	return count
}

func main() {
	var T tabGempa
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].nama, &T[i].tahun, &T[i].magnitudo)
	}

	for i := 0; i < n; i++ {
		fmt.Printf("%s %d %.1f %s\n", T[i].nama, T[i].tahun, T[i].magnitudo, kategori(T[i].magnitudo))
	}

	terkuat := idxTerkuat(T, n)
	fmt.Printf("Rata-rata magnitudo: %.2f\n", rataMagnitudo(T, n))
	fmt.Printf("Gempa terkuat: %s %d %.1f\n", T[terkuat].nama, T[terkuat].tahun, T[terkuat].magnitudo)
	fmt.Printf("Jumlah gempa kategori Besar: %d\n", hitungKategori(T, n, "Besar"))
}
```
##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](unguided/fungsi/output.png)


#### Deskripsi
Program ini mencatat data kejadian gempa bumi (`nama`, `tahun`, dan `magnitudo`) dalam array `tabGempa` dan mengolahnya menggunakan empat fungsi. Fungsi `kategori` mengklasifikasikan nilai magnitudo ke dalam predikat `"Minor"`, `"Sedang"`, `"Kuat"`, atau `"Besar"`. Fungsi `rataMagnitudo` menghitung rata-rata magnitudo seluruh gempa, fungsi `idxTerkuat` mencari indeks gempa dengan magnitudo terbesar (kemunculan pertama apabila terdapat nilai sama), dan fungsi `hitungKategori` memanggil fungsi `kategori` di dalam perulangan untuk menghitung jumlah gempa yang termasuk kategori `"Besar"`.

## Prosedur

### 2. nim.go
```go
package main

import "fmt"

const NMAX int = 2002

type tabNIM [NMAX]int

func cariNIM(T tabNIM, n, x int, idx *int) {
	*idx = -1
	for i := 0; i < n; i++ {
		if T[i] == x {
			*idx = i
			break
		}
	}
}

func ubahNIM(T *tabNIM, idx, baru int) {
	T[idx] = baru
}

func cetak(T tabNIM, n int) {
	for i := 0; i < n; i++ {
		fmt.Println(T[i])
	}
}

func main() {
	var T tabNIM
	var n, cari, baru, idx int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i])
	}

	fmt.Scan(&cari)
	cariNIM(T, n, cari, &idx)

	if idx != -1 {
		fmt.Scan(&baru)
		fmt.Printf("Mahasiswa dengan NIM %d terdaftar pada posisi ke-%d\n", cari, idx+1)
		ubahNIM(&T, idx, baru)
		fmt.Println("Daftar NIM setelah terjadi perubahan data:")
		cetak(T, n)
	} else {
		fmt.Println("NIM tidak ditemukan dalam sistem")
	}
}
```
##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](unguided/prosedur/output.png)


#### Deskripsi
Program ini mengelola daftar NIM mahasiswa dalam array `tabNIM` menggunakan tiga prosedur berbasis parameter pointer dan nilai. Prosedur `cariNIM` melakukan pencarian sekuensial untuk mencocokkan NIM yang dicari dan mengirimkan indeks hasilnya melalui pointer `*idx` (atau `-1` jika tidak ditemukan). Apabila NIM terdaftar, program membaca NIM pengganti, menampilkan nomor urut posisi (`idx + 1`), memanggil prosedur `ubahNIM` untuk memperbarui elemen array pada indeks tersebut melalui pointer `*tabNIM`, dan menampilkan daftar NIM terbaru menggunakan prosedur `cetak`.

## Kesimpulan
Berdasarkan praktikum Modul 10 mengenai Fungsi dan Prosedur pada bahasa pemrograman Go, kita dapat menyimpulkan beberapa hal sebagai berikut:

1. **Fungsi** efektif digunakan untuk operasi komputasi, klasifikasi, dan pencarian yang menghasilkan satu nilai keluaran spesifik melalui pernyataan `return`.
2. **Prosedur** pada Go diimplementasikan sebagai fungsi tanpa tipe nilai kembalian, yang memanfaatkan mekanisme **pointer** (`*` dan `&`) pada parameter *out* maupun *in/out* agar perubahan nilai di dalam subprogram tetap tersimpan pada variabel pemanggil.
3. Penggunaan subprogram yang dipadukan dengan `struct` dan `array` menjadikan struktur kode lebih terorganisir, modular, dan mudah dipelihara.

## Referensi
1. The Go Authors. A Tour of Go — Functions. Diakses pada 13 Desember 2026 melalui https://go.dev/tour/basics/4

2. The Go Authors. A Tour of Go — Pointers. Diakses pada 13 Desember 2026 melalui https://go.dev/tour/moretypes/1

3. The Go Authors. Effective Go — Functions and Pointers. Diakses pada 13 Desember 2026 melalui https://go.dev/doc/effective_go

