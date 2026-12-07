package main

import "fmt"

const NMAX = 1000

type Wisudawan struct {
	nim      string
	nama     string
	eprt     int
	semester int
	ipk      float64
}

type tabWisudawan [NMAX]Wisudawan

// Procedure untuk mengisi data hingga bertemu sentinel "none" atau mencapai NMAX
func isiData(T *tabWisudawan, n *int) {
	var nim string
	*n = 0
	fmt.Scan(&nim)
	for nim != "none" && *n < NMAX {
		T[*n].nim = nim
		fmt.Scan(&T[*n].nama, &T[*n].eprt, &T[*n].semester, &T[*n].ipk)
		*n++
		if *n < NMAX {
			fmt.Scan(&nim)
		}
	}
}

// Function mencari nilai EPRT tertinggi (asumsi n >= 1)
func eprtTertinggi(T tabWisudawan, n int) int {
	max := T[0].eprt
	for i := 1; i < n; i++ {
		if T[i].eprt > max {
			max = T[i].eprt
		}
	}
	return max
}

// Function mencari nilai IPK terendah (asumsi n >= 1)
func ipkTerendah(T tabWisudawan, n int) float64 {
	min := T[0].ipk
	for i := 1; i < n; i++ {
		if T[i].ipk < min {
			min = T[i].ipk
		}
	}
	return min
}

// Function menghitung rata-rata jumlah semester (asumsi n >= 1)
func rataRataSemester(T tabWisudawan, n int) float64 {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].semester
	}
	return float64(total) / float64(n)
}

func main() {
	var data tabWisudawan
	var n int

	isiData(&data, &n)

	if n == 0 {
		fmt.Println("Tidak ada data")
	} else {
		fmt.Printf("EPRT tertinggi: %d\n", eprtTertinggi(data, n))
		fmt.Printf("IPK terendah: %.2f\n", ipkTerendah(data, n))
		fmt.Printf("Rata-rata semester: %.2f\n", rataRataSemester(data, n))
	}
}