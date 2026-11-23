package main

import "fmt"

func hitungLuas(alas, tinggi int, luas *float64) {
	*luas = float64(alas) * float64(tinggi) / 2
}

func main() {
	var n, alas, tinggi int

	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		fmt.Scan(&alas, &tinggi)

		var luas float64
		hitungLuas(alas, tinggi, &luas)
		fmt.Println(luas)
	}
}
