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