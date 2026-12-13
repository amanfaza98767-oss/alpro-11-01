# <h1 align="center">Tugas Pendahuluan Modul 10 - Fungsi dan Prosedur </h1>
<p align="center">Amanullah Risky Maya Sekti - 109092600020</p>

## Fungsi

### 1. rapot.go
```go
package main

import "fmt"

const NMAX int = 999

type rapot struct {
	matkul string
	nilai  int
}

type tabRapot [NMAX]rapot

func nilaiHuruf(x int) string {
	if x > 80 {
		return "A"
	} else if x > 70 {
		return "AB"
	} else if x > 65 {
		return "B"
	} else if x > 60 {
		return "BC"
	} else if x > 50 {
		return "C"
	} else if x > 40 {
		return "D"
	} else {
		return "E"
	}
}

func rataRata(T tabRapot, n int) float64 {
	var total int = 0
	for i := 0; i < n; i++ {
		total += T[i].nilai
	}
	if n == 0 {
		return 0
	}
	return float64(total) / float64(n)
}

func main() {
	var data tabRapot
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&data[i].matkul, &data[i].nilai)
	}

	for i := 0; i < n; i++ {
		fmt.Println(data[i].matkul, data[i].nilai, nilaiHuruf(data[i].nilai))
	}

	fmt.Printf("Rata-rata nilai: %.2f\n", rataRata(data, n))
}
```
##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](tp/fungsi/soal1/output.png)


#### Deskripsi
Program ini mengolah data nilai mata kuliah mahasiswa menggunakan tipe bentukan (`struct`) `rapot` yang disimpan dalam array statis `tabRapot`. Program menerima jumlah mata kuliah $N$, lalu membaca pasangan nama mata kuliah dan nilai angkanya. Pengolahan data dipisahkan ke dalam dua fungsi utama: `nilaiHuruf` untuk mengonversi rentang nilai angka ke predikat huruf (`A` hingga `E`) menggunakan percabangan bersyarat, dan `rataRata` untuk menjumlahkan seluruh nilai lalu menghitung nilai rata-ratanya dalam tipe `float64`. Hasil konversi tiap mata kuliah beserta rata-rata akhir dua angka di belakang koma kemudian ditampilkan ke layar.
### 2. inputnilai.go

```go
package main

import "fmt"

const NMAX int = 100

type student struct {
	nim   string
	name  string
	grade float64
}

type students [NMAX]student

func cariNIM(T students, n int, nim string) int {
	for i := 0; i < n; i++ {
		if T[i].nim == nim {
			return i
		}
	}
	return -1
}

func rataRata(T students, n int) float64 {
	var total float64 = 0
	for i := 0; i < n; i++ {
		total += T[i].grade
	}
	if n == 0 {
		return 0
	}
	return total / float64(n)
}

func main() {
	var T students
	var n int = 0
	var nim, name string
	var grade float64

	for {
		fmt.Scan(&nim)
		if nim == "STOP" {
			break
		}
		fmt.Scan(&name, &grade)

		if cariNIM(T, n, nim) == -1 && n < NMAX {
			T[n] = student{
				nim:   nim,
				name:  name,
				grade: grade,
			}
			n++
		}
	}

	for i := 0; i < n; i++ {
		fmt.Println(T[i].nim, T[i].name, T[i].grade)
	}

	fmt.Printf("Rata-rata nilai: %.2f\n", rataRata(T, n))
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](tp/fungsi/soal2/output.png)


#### Deskripsi
Program ini digunakan untuk mencatat data nilai ujian mahasiswa (`nim`, `name`, dan `grade`) secara berulang hingga masukan NIM berupa `"STOP"`. Sebelum data baru disimpan ke dalam array `students`, program memanggil fungsi `cariNIM` untuk memeriksa secara sekuensial apakah NIM tersebut sudah terdaftar sebelumnya. Jika fungsi mengembalikan `-1` (belum ada), data akan ditambahkan ke array sehingga entri duplikat otomatis terabaikan dan hanya data pertama yang dipertahankan. Setelah pembacaan selesai, program menampilkan seluruh data mahasiswa yang unik beserta rata-rata nilainya yang dihitung melalui fungsi `rataRata`.

## Prosedur

### 1. sekolah.go
```go
package main

import "fmt"

const NMAX int = 1001

type tabMurid [NMAX]string

func cariMurid(T tabMurid, n int, nama string, posisi *int, ketemu *bool) {
	*ketemu = false
	for i := 0; i < n; i++ {
		if T[i] == nama {
			*ketemu = true
			*posisi = i + 1
			break
		}
	}
}

func hitungHuruf(T tabMurid, n int, h byte, jumlah *int) {
	*jumlah = 0
	for i := 0; i < n; i++ {
		if len(T[i]) > 0 && T[i][0] == h {
			*jumlah++
		}
	}
}

func main() {
	var T tabMurid
	var n, posisi, jumlah int
	var namaCari string
	var ketemu bool

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i])
	}
	fmt.Scan(&namaCari)

	cariMurid(T, n, namaCari, &posisi, &ketemu)
	hurufAwal := namaCari[0]
	hitungHuruf(T, n, hurufAwal, &jumlah)

	if ketemu {
		fmt.Printf("Murid terdaftar dan berada di urutan absen ke-%d\n", posisi)
	} else {
		fmt.Println("Murid tidak terdaftar")
	}

	fmt.Printf("Jumlah murid dengan huruf awal %c: %d\n", hurufAwal, jumlah)
}
```
##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](tp/prosedur/soal1/output.png)


#### Deskripsi
Program ini mengelola daftar nama murid berdasarkan urutan absen dalam array `tabMurid` dan memanfaatkan dua prosedur dengan parameter keluaran berupa pointer (`*int` dan `*bool`). Prosedur `cariMurid` menelusuri array untuk mencari kecocokan nama; jika ditemukan, status `ketemu` diatur menjadi `true` dan `posisi` diisi indeks ditambah satu (`i + 1`). Sementara itu, prosedur `hitungHuruf` menghitung berapa banyak nama murid dalam daftar yang memiliki karakter indeks pertama (`T[i][0]`) sama dengan huruf awal nama yang dicari.

### 2. penduduk.go
``` go
package main

import "fmt"

const NMAX int = 1000

type penduduk struct {
	nama  string
	tahun int
	kota  string
}

type tabPenduduk [NMAX]penduduk

func cariTahun(T tabPenduduk, n, th int, idx *int) {
	*idx = -1
	for i := 0; i < n; i++ {
		if T[i].tahun == th {
			*idx = i
			break
		}
	}
}

func tertuaTermuda(T tabPenduduk, n int, tua, muda *penduduk) {
	*tua = T[0]
	*muda = T[0]

	for i := 1; i < n; i++ {
		if T[i].tahun < tua.tahun {
			*tua = T[i]
		}
		if T[i].tahun > muda.tahun {
			*muda = T[i]
		}
	}
}

func main() {
	var T tabPenduduk
	var n, thCari, idx int
	var tua, muda penduduk

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].nama, &T[i].tahun, &T[i].kota)
	}
	fmt.Scan(&thCari)

	cariTahun(T, n, thCari, &idx)
	tertuaTermuda(T, n, &tua, &muda)

	if idx != -1 {
		fmt.Printf("%s %d %s ditemukan di index ke-%d\n", T[idx].nama, T[idx].tahun, T[idx].kota, idx)
	} else {
		fmt.Println("Data tidak ditemukan")
	}

	fmt.Printf("Penduduk tertua: %s (%d)\n", tua.nama, tua.tahun)
	fmt.Printf("Penduduk termuda: %s (%d)\n", muda.nama, muda.tahun)
}
```
##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](tp/prosedur/soal2/output.png)


#### Deskripsi
Program ini menyimpan sekumpulan data penduduk (`nama`, `tahun`, dan `kota`) ke dalam array `tabPenduduk` dan mengolahnya menggunakan dua prosedur. Prosedur `cariTahun` mencari kemunculan pertama tahun lahir yang diminta secara beruntun dan mengirimkan indeksnya melalui parameter pointer `idx` (atau `-1` jika tidak ditemukan). Prosedur `tertuaTermuda` melakukan pembandingan seluruh elemen array untuk menemukan penduduk dengan tahun lahir terkecil (tertua) dan tahun lahir terbesar (termuda), lalu mengembalikan kedua struktur data tersebut melalui parameter pointer `tua` dan `muda`.

## Kesimpulan
Dari pengerjaan Tugas Pendahuluan Modul 10 ini, dapat dipahami perbedaan mendasar serta penerapan **fungsi** dan **prosedur** dalam bahasa pemrograman Go (Golang) untuk memodularisasi program yang mengolah tipe data bentukan (*struct*) dan larik (*array*):

1. **Fungsi (*Function*)** digunakan ketika subprogram bertugas melakukan komputasi atau pencarian yang menghasilkan satu nilai balik (*return value*) spesifik, seperti konversi nilai huruf, perhitungan rata-rata, maupun pencarian indeks data.
2. **Prosedur (*Procedure*)** pada Go diimplementasikan sebagai fungsi tanpa nilai kembalian (*void*), di mana perubahan nilai pada parameter keluaran (*out* atau *in/out*) dilakukan dengan mekanisme pengiriman alamat memori menggunakan **pointer** (`*` dan `&`), sehingga mampu memodifikasi lebih dari satu variabel sekaligus di dalam fungsi pemanggil.
3. **Pemisahan Logika (Modularitas)** membuat alur program utama (`main`) menjadi lebih ringkas, mudah dibaca, dan terstruktur karena setiap tugas spesifik ditangani oleh subprogram masing-masing.
