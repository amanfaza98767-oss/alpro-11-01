package main

import "fmt"

const NMAX int = 100

type nilaimhs struct {
	nim   int
	nilai int
	grade string
}

type tabnilai [NMAX]nilaimhs

func tentukangrade(nilai int) string {
	if nilai >= 80 {
		return  "A"
	} else if nilai >= 70 {
		return  "B"
	} else if nilai >= 60 {
		return  "C"
	} else if nilai >= 50 {
		return  "D"
	} else {
		return  "E"
	} 
}

func inputdata(T *tabnilai, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].nim, &T[i].nilai)
		T[i].grade = tentukangrade(T[i].nilai)
	}
}

func cetakrekap(T tabnilai, n int) {
	fmt.Println("Rekap nilai UTS")
	for i := 0;i < n;i++ {
		fmt.Printf("%d %d (%s)\n", T[i].nim, T[i].nilai, T[i].grade)
	}
}

func mencarinim(T tabnilai, n, nimcari int)int {
	for i := 0;i < n;i++ {
		if T[i].nim == nimcari {
			return i
		}
	}
	return -1
}
func main () {
	var n, q int
	var data tabnilai

	fmt.Scan(&n, &q)

	inputdata(&data, n)
	cetakrekap(data, n)
}