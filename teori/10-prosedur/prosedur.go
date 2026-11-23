package main
import "fmt"

func add(a, b int32) int32 { // fungsi punya keyword tipe data kembali dan return
	return a+b
}


func eating() { // prosedur punya keyword void dan tidak return
	fmt.Println("saya lapar")
	fmt.Println("saya ngambil piring")
	fmt.Println("saya ngambil nasi dan beberapa lauk")
	fmt.Println("saya makan")
}

func hitungF (x, y int) {
	var hasil int
	hasil = 2*x + y - 5
	fmt.Println(hasil)
}// prosedur

func hitungFF(x, y int) int {
	var hasil int
	hasil = 2*x + y - 5
	return hasil
}// fungsi


func main() {
	fmt.Println(hitungFF(2, 3))
	x := 2
	y := 3
	hitungF(2, 3)
	hitungF(x, y)
	hitungF(x, 3)
	fmt.Println(add(2, 3)) //cara panggil fungsi
	eating() // cara panggil prosedur
	//fmt.prinln(eating()) //cara panggil prosedur dengan return
}