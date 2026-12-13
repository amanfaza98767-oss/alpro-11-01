# <h1 align="center">Tugas Pendahuluan Modul 07 - Percabangan</h1>
<p align="center">Amanullah Risky Maya Sekti - 109092600020</p>

### 1. Jelaskan perbedaan antara if, if-else, else if, dan switch pada bahasa pemrograman Go! Sebutkan juga dua perbedaan switch pada Go dibandingkan dengan switch pada Java.

- if digunakan untuk menjalankan kode jika suatu kondisi bernilai benar (true).
- if-else digunakan untuk memilih satu dari dua kemungkinan berdasarkan kondisi. Jika kondisi if salah, blok else dijalankan.
- else if digunakan untuk memeriksa beberapa kondisi secara berurutan. Kondisi pertama yang benar akan dijalankan.
- switch digunakan untuk memilih tindakan berdasarkan nilai atau kondisi tertentu. Setiap pilihan ditulis dalam blok case, sedangkan default dijalankan jika tidak ada pilihan yang cocok.

- Perilaku case: Pada Go, setiap case secara otomatis berhenti setelah dijalankan sehingga tidak perlu menggunakan break. Pada Java, switch tradisional memerlukan break untuk mencegah eksekusi berlanjut ke case berikutnya.
- Ekspresi switch: Go memungkinkan switch tanpa ekspresi, sehingga setiap case dapat berisi kondisi boolean. Java juga mendukung switch dengan berbagai bentuk ekspresi pada versi modern, tetapi penggunaan switch tanpa ekspresi untuk memeriksa kondisi boolean secara langsung bukan sintaks standar Java.




### 2. bilangan.go

```go
package main

import "fmt"

func main() {
	var angka int
	fmt.Scan(&angka)

	if angka == 0 {
		fmt.Print("Nol")
	} else {
		if angka%2 == 0 {
			fmt.Print("Genap, ")
		} else {
			fmt.Print("Ganjil, ")
		}

		if angka > 0 {
			fmt.Println("Positif")
		} else {
			fmt.Println("Negatif")
		}
	}
}

```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](tp/Soal2/output.png)


#### Deskripsi
Program ini digunakan untuk mengidentifikasi sifat sebuah bilangan bulat yang dimasukkan oleh pengguna menggunakan struktur percabangan bersarang (nested if). Pertama, program memeriksa apakah nilai angka sama dengan 0; jika benar, program mencetak "Nol". Jika tidak, program menjalankan dua pengecekan independen

### 3 hari.go
```go
package main
import "fmt"

func main() {
	var hari int
	fmt.Scan(&hari)

	switch hari {
	case 1:
		fmt.Println("Senin")
	case 2:
		fmt.Println("Selasa")
	case 3:
		fmt.Println("Rabu")
	case 4:
		fmt.Println("Kamis")
	case 5:
		fmt.Println("Jumat")
	case 6:
		fmt.Println("Sabtu (akhir pekan)")
	case 7:
		fmt.Println("Minggu (akhir pekan)")
	default:
		fmt.Println("Nomor hari tidak valid")
	}
}
```
##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](tp/Soal3/output.png)


#### Deskripsi
Program ini berfungsi untuk mengonversi input angka bulat (1 hingga 7) menjadi nama hari menggunakan struktur percabangan switch-case. Variabel hari dievaluasi terhadap setiap case secara berurutan

### 4 terbesar.go
``` go
package main
import "fmt"

func main() {
	var a, b, c int
	fmt.Scan(&a, &b, &c)

	terbesar := a

	if b > terbesar {
		terbesar = b
	}
	if c > terbesar {
		terbesar = c
	}
	fmt.Println(terbesar)
}
```
##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](tp/Soal4/output.png)


#### Deskripsi
Program ini mencari nilai maksimum dari tiga buah bilangan bulat (a, b, dan c) menggunakan percabangan if berurutan. Program menginisialisasi variabel terbesar dengan nilai awal a sebagai acuan sementara. Selanjutnya, program membandingkan terbesar dengan b (jika b lebih besar, nilai terbesar diperbarui menjadi b), lalu membandingkannya kembali dengan c (jika c lebih besar, nilai terbesar diperbarui menjadi c). Terakhir, nilai akhir terbesar ditampilkan ke layar.

## Kesimpulan
Struktur percabangan pada bahasa Go memungkinkan program mengambil keputusan berdasarkan kondisi logika tertentu menggunakan if, if-else, else if, maupun switch. Pemilihan struktur yang tepat membuat alur logika program lebih terstruktur dan mudah dibaca—seperti penggunaan if untuk pengecekan rentang atau perbandingan nilai, serta switch untuk pencocokan nilai diskrit yang memiliki banyak cabang tanpa perlu menuliskan perintah break secara manual.
