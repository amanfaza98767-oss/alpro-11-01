package main

import "fmt"

const NMAX = 100

type Monster struct {
	nama    string
	hp      int
	attack  int
	defense int
	speed   int
}

type TabMonster [NMAX]Monster

func prosesDataMonster(T TabMonster, n int, x string) (string, string, bool, Monster) {
	idxMax := 0
	idxMin := 0

	// Mencari indeks HP tertinggi dan terendah
	for i := 1; i < n; i++ {
		if T[i].hp > T[idxMax].hp {
			idxMax = i
		}
		if T[i].hp < T[idxMin].hp {
			idxMin = i
		}
	}

	// Sequential Search berdasarkan nama
	ditemukan := false
	var hasil Monster
	i := 0
	for i < n && !ditemukan {
		if T[i].nama == x {
			ditemukan = true
			hasil = T[i]
		} else {
			i++
		}
	}

	return T[idxMax].nama, T[idxMin].nama, ditemukan, hasil
}

func main() {
	var dataMonster TabMonster
	var n int
	var cariNama string

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&dataMonster[i].nama, &dataMonster[i].hp, &dataMonster[i].attack, &dataMonster[i].defense, &dataMonster[i].speed)
	}
	fmt.Scan(&cariNama)

	namaMax, namaMin, ketemu, hasilCari := prosesDataMonster(dataMonster, n, cariNama)

	fmt.Println(namaMax)
	fmt.Println(namaMin)
	if ketemu {
		fmt.Printf("%s %d %d %d %d\n", hasilCari.nama, hasilCari.hp, hasilCari.attack, hasilCari.defense, hasilCari.speed)
	} else {
		fmt.Println("Monster tidak ditemukan")
	}
}