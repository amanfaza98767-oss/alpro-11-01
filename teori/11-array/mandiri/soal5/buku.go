package main

import "fmt"

type buku struct {
	kode     string
	judul    string
	penerbit string
	tahun    int
}

type tabBuku [500]buku

func tambahBuku(T *tabBuku, N *int) {
	if *N >= 500 {
		fmt.Println("data penuh")
	} else {
		fmt.Scan(&T[*N].kode)
		fmt.Scan(&T[*N].judul)
		fmt.Scan(&T[*N].penerbit)
		fmt.Scan(&T[*N].tahun)

		*N++
	}
}

func cetak(T tabBuku, N int, X string) {
	for i := 0; i < N; i++ {
		if T[i].penerbit == X {
			fmt.Println("Kode:", T[i].kode,
				", Judul:", T[i].judul,
				", Penerbit:", T[i].penerbit,
				", Tahun:", T[i].tahun)
		}
	}
}

func main() {
	var T tabBuku
	var N int
	var X string

	N = 0

	for i := 0; i < 10; i++ {
		tambahBuku(&T, &N)
	}

	fmt.Scan(&X)

	cetak(T, N, X)
}