package main

import "fmt"

const nMax = 1000

type TabInt [nMax]int

func main() {
	data := TabInt{18, 7, 25, 7, 12, 31}
	n := 6
	aktif := data[:n]


	fmt.Println("jumlah data pada variabel aktif adalah: ",len(aktif))
}