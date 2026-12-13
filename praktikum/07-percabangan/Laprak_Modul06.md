# <h1 align="center">Laporan Praktikum Modul 07 - Percabangan</h1>
<p align="center">Amanullah Risky Maya Sekti - 109092600020 </p>

## Dasar Teori

### A. Konsep Percabangan (Control Flow)
Percabangan adalah mekanisme kontrol alur program yang memungkinkan komputer mengambil keputusan dan mengeksekusi blok kode tertentu berdasarkan evaluasi suatu kondisi ekspresi boolean (true atau false). Dengan percabangan, program dapat merespons berbagai variasi masukan secara dinamis tanpa harus menjalankan seluruh baris kode secara sekuensial dari atas ke bawah.
### B. Percabangan if, if-else, dan else if pada Go
Pada bahasa pemrograman Go, pernyataan if mengevaluasi kondisi boolean tanpa memerlukan tanda kurung ( ) di sekitar kondisi, namun mewajibkan tanda kurung kurawal { } sebagai pembatas blok kode:

if: Mengeksekusi blok kode hanya jika kondisi bernilai true.

if-else: Menyediakan jalur alternatif (else) yang akan dijalankan apabila kondisi if bernilai false.

else if: Digunakan untuk menguji beberapa kondisi bertingkat secara berurutan. Program akan menjalankan blok pertama yang memenuhi kondisi true dan melewati sisa kondisi di bawahnya.

Short Statement pada if: Go mendukung deklarasi variabel singkat sebelum kondisi (contoh: if x := hitung(); x > 0), di mana ruang lingkup (scope) variabel tersebut hanya berlaku di dalam blok if-else terkait.

### C. Percabangan switch pada Go
Struktur switch digunakan untuk menyederhanakan pencabangan banyak kondisi yang membandingkan satu nilai atau ekspresi terhadap beberapa kemungkinan (case). Karakteristik utama switch pada Go meliputi:

Tanpa break Otomatis: Setiap blok case akan berhenti secara otomatis setelah selesai dieksekusi sehingga tidak terjadi fallthrough ke case berikutnya (kecuali jika kata kunci fallthrough ditulis secara eksplisit).

Multi-nilai dalam Satu case: Satu case dapat menampung beberapa nilai yang dipisahkan dengan tanda koma (contoh: case 1, 3, 5:).

Blok default: Bersifat opsional dan akan dijalankan apabila tidak ada satu pun case yang cocok dengan nilai ekspresi.
<!-- Tambahkan poin A, B, C, ... atau sub-topik 1, 2, 3, ... sesuai kebutuhan modul -->

## Guided

### 1. kabisat

```go
package main
import "fmt"

func main() {
	var tahun int
	fmt.Scan(&tahun)

	if (tahun % 400 == 0) || (tahun % 4 == 0 && tahun % 100 != 0) {
		fmt.Println("ya")
		
	} else {
		fmt.Println("tidak")
	}
}
```
#### Deskripsi
Program ini digunakan untuk menentukan apakah suatu tahun merupakan tahun kabisat atau bukan berdasarkan aturan kalender Gregorian. Program membaca input bilangan bulat tahun, kemudian mengevaluasi dua syarat menggunakan operator logika OR (||) dan AND (&&)

### 2. segitiga

```go
package main
import "fmt"

func main() {
	var a, b, c int
	fmt.Scan(&a, &b, &c)

	if a<= 0 || b <= 0 || c <= 0 || a+b <= c || b+c <= a || a+c <= b {
		fmt.Println("bukan segitiga")
	} else if a == b && b == c {
		fmt.Println("segitiga sama sisi")
	} else if a == b || a == c || b == c {
		fmt.Println("segitiga sama kaki")
	} else {
		fmt.Println("segitiga sembarang")
	}
	

}
```
#### Deskripsi
Program ini mengklasifikasikan jenis segitiga berdasarkan panjang tiga buah sisi (a, b, dan c) menggunakan struktur percabangan bertingkat if - else if - else

### 3. kalkulator
```go
package main
import "fmt"

func main() {
	var a, b int
	var op string
	fmt.Scan(&a, &op, &b)

	switch op {
	case "+":
		fmt.Println(a+b)
	case "-" :
		fmt.Println(a-b)
	case "*" :
		fmt.Println(a*b)
	case "/" :
		if b == 0 {
			fmt.Println("Error: pembagian dengan nol")
		} else {
			fmt.Printf("%.2f\n", float64(a)/float64(b))
		}
	case "%" :
		if b == 0 {
			fmt.Println("Error: pembagian dengan nol")
		} else {
			fmt.Println(a%b)
		}
	default:
		fmt.Println("Error: Operator tidak valid")
	}
}
```
#### Deskripsi
Program ini mengimplementasikan kalkulator aritmatika sederhana untuk dua bilangan bulat (a dan b) dengan operator string (op). Percabangan switch digunakan untuk mencocokkan operator +, -, *, /, dan %. Khusus untuk operasi pembagian (/) dan sisa bagi (%), program menyertakan validasi if b == 0 untuk mencegah kesalahan pembagian dengan nol (division by zero), serta melakukan konversi tipe ke float64 pada pembagian agar menghasilkan output dua angka di belakang koma (%.2f). Jika operator tidak dikenali, blok default menampilkan pesan error.

### 4. ongkir.go
```go
package main
import ("fmt"
"math"
)

func main() {
	var berat float64
	var zona int
	var layanan string

	fmt.Scan(&berat, &zona, &layanan)

	if berat > 30 {
		fmt.Println("Berat melebihi batas maksimun (30 Kg)")
		return
	}
	var tarifPerKg int

	switch zona {
	case 1:
		tarifPerKg = 10000
	case 2:
		tarifPerKg = 15000
	case 3:
		tarifPerKg = 25000
	default:
		fmt.Println("zona tidak valid")
		return
	}

	beratBulat := int(math.Ceil(berat))
	total := beratBulat * tarifPerKg

	if layanan == "Express" {
		total += total / 2
	} else if layanan != "reguler"{
		fmt.Println("layanan tidak tersedia")
		return
	}

	fmt.Println(beratBulat)
	fmt.Println(total)
}
```
#### Deskripsi
Program ini menghitung total biaya pengiriman paket berdasarkan berat (float64), kode zona (int), dan jenis layanan (string) dengan alur validasi bertahap

## Unguided

### 1. besok.go
```go
package main
import "fmt"

func main() {
	var tanggal, bulan, tahun int
	fmt.Scan(&tanggal, &bulan, &tahun)

	kabisat := tahun%400 == 0 || (tahun%4 == 0 && tahun%100 !=0)

	jumlahHari := 0

	if bulan >= 1 && bulan <= 12 {
		switch bulan {
		case 1, 3, 5, 7, 8, 10, 12:
			jumlahHari = 31
		case 4, 6, 9, 11:
			jumlahHari = 30
		case 2:
			if kabisat {
				jumlahHari = 29
			} else {
				jumlahHari = 28
			}
		}
	}
	if tanggal < 1 || tanggal > jumlahHari {
		fmt.Println("Tanggal tidak valid")
	} else {
		tanggal++
		if tanggal > jumlahHari {
			tanggal = 1
			bulan++
			
			if bulan > 12 {
				bulan = 1
				
				tahun ++
			}
		}
		fmt.Printf("Tanggal valid\n%d/%d/%d\n",
		tanggal, bulan, tahun)
	}
}
```
##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](unguided/soal1/output.png)


#### Deskripsi
Program ini memvalidasi sebuah tanggal (tanggal, bulan, tahun) dan menentukan tanggal keesokan harinya (next day). Langkah kerja program meliputi

### 2. kereta.go
```go
package main
import "fmt"

func main() {
	var kelas, hari string
	var usia int

	fmt.Scan(&kelas, &usia, &hari)
	
	var harga float64

	switch kelas {
	case "Ekonomi":
		harga = 100000
	case "Bisnis":
		harga = 200000
	case "Eksekutif":
		harga = 350000
	default:
fmt.Println("kelas tidak valid")
return
	}

	if hari == "Sabtu" || hari == "Minggu" {
		harga = harga * 1.2
	}

	if usia < 3 {
		harga = 0
	} else if usia <=12 {
		harga = harga * 0.5
	} else if usia >= 60 {
		harga = harga * 0.7
	} 
	fmt.Printf("%.0f\n", harga)
}
```
##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](unguided/soal2/output.png)


#### Deskripsi
Program ini menghitung harga akhir tiket kereta api berdasarkan tiga parameter masukan: kelas, usia, dan hari keberangkatan. Perhitungan dilakukan secara berurutan

## Kesimpulan
Struktur percabangan (if, if-else, else if, dan switch) memegang peranan penting dalam membangun logika pengambilan keputusan pada pemrograman Go. Melalui praktikum ini, dapat disimpulkan bahwa struktur if - else if lebih efektif digunakan untuk mengevaluasi kondisi berbasis rentang nilai, perbandingan pertidaksamaan, maupun gabungan operator logika kompleks (seperti pengecekan tahun kabisat dan diskon usia). Sementara itu, struktur switch memberikan penulisan kode yang lebih ringkas, rapi, dan mudah dibaca untuk pencocokan nilai diskrit yang memiliki banyak cabang (seperti menu operator kalkulator, kode zona ongkir, dan kategori kelas tiket) tanpa risiko fallthrough karena mekanisme penghentian kasus otomatis pada Go.

## Referensi
1. The Go Authors. A Tour of Go — If and else. Diakses pada 13 Desember 2026 melalui https://go.dev/tour/flowcontrol/5

2. The Go Authors. A Tour of Go — Switch. Diakses pada 13 Desember 2026 melalui https://go.dev/tour/flowcontrol/9

3. The Go Authors. Effective Go — Control Structures. Diakses pada 13 Desember 2026 melalui https://go.dev/doc/effective_go#control-structures