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