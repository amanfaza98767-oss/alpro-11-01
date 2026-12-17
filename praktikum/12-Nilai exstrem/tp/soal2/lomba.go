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