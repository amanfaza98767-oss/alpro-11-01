# <h1 align="center">Tugas Pendahuluan Modul 11 - Array </h1>
<p align="center">Amanullah Risky Maya Sekti - 109092600020</p>

### 1. pelamar.go
```go
package main

import "fmt"

const NMAX int = 100

type applicant struct {
	id, name     string
	testGrade    float64
	testDuration int
}

type applicants [NMAX]applicant

func salinLolos(A applicants, n int, batas float64, B *applicants, m *int) {
	*m = 0
	for i := 0; i < n; i++ {
		if A[i].testGrade >= batas {
			B[*m] = A[i]
			*m++
		}
	}
}

func rataDurasi(B applicants, m int) float64 {
	if m == 0 {
		return 0
	}
	total := 0
	for i := 0; i < m; i++ {
		total += B[i].testDuration
	}
	return float64(total) / float64(m)
}

func main() {
	var dataA, dataB applicants
	var n, m int
	var id string
	var batas float64

	fmt.Scan(&id)
	for id != "END" && n < NMAX {
		dataA[n].id = id
		fmt.Scan(&dataA[n].name, &dataA[n].testGrade, &dataA[n].testDuration)
		n++
		fmt.Scan(&id)
	}
	fmt.Scan(&batas)

	salinLolos(dataA, n, batas, &dataB, &m)

	fmt.Println("Data awal:")
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %.1f %d\n", dataA[i].id, dataA[i].name, dataA[i].testGrade, dataA[i].testDuration)
	}

	fmt.Printf("Pelamar lolos (nilai >= %.1f):\n", batas)
	if m == 0 {
		fmt.Println("Tidak ada pelamar yang lolos")
	} else {
		for i := 0; i < m; i++ {
			fmt.Printf("%s %s %.1f %d\n", dataB[i].id, dataB[i].name, dataB[i].testGrade, dataB[i].testDuration)
		}
		fmt.Printf("Jumlah pelamar lolos: %d\n", m)
		fmt.Printf("Rata-rata durasi: %.2f menit\n", rataDurasi(dataB, m))
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](tp/soal1/output.png)


#### Deskripsi
program ini digunakan untuk menyelesaikan data melamar kerja berdasarkan batas nilai kelulusan yang diberikan.
### 2. bilangan.go

```go
package main

import "fmt"

const NMAX int = 9999

type arrString [NMAX]string

func bacaData(A *arrString, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func cetakData(A arrString, n int) {
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(A[i])
	}
	fmt.Println(".")
}

func sisipData(A *arrString, n *int, p int, x string) {
	for i := *n; i >= p; i-- {
		A[i] = A[i-1]
	}
	A[p-1] = x
	*n++
}

func hapusData(A *arrString, n *int, q int) {
	for i := q - 1; i < *n-1; i++ {
		A[i] = A[i+1]
	}
	*n--
}

func main() {
	var data arrString
	var n, p, q int
	var x string

	fmt.Scan(&n)
	bacaData(&data, n)
	fmt.Scan(&p, &x)
	fmt.Scan(&q)

	fmt.Print("Data awal: ")
	cetakData(data, n)

	sisipData(&data, &n, p, x)
	fmt.Print("Setelah penyisipan: ")
	cetakData(data, n)

	hapusData(&data, &n, q)
	fmt.Print("Setelah penghapusan: ")
	cetakData(data, n)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](tp/Soal2/output.png)


#### Deskripsi
Program ini dipakai untuk menyisipkan dan menghapus data nama di dalam array string. Penomoran pada input dimulai dari 1.


## Kesimpulan
Array itu ukurannya tetap dan dikirim sebagai salinan (pas by value) saat masuk ke fungsi/prosedur. Jadi, kalau isi array atau jumlah datanya perlu diubah di dalam subprogram (seperti di salinLolos, bacaData, sisipData, dan hapusData), parameternya wajib pakai pointer (*). Selain itu, ururtan pergeseran elemen juga penting: geser dari belakang ke kanan saat menyisipkan data, dan dari depan ke kiri saat menghapus data, supaya isi array tetap rapi dan tidak ada yang tertimpa.
