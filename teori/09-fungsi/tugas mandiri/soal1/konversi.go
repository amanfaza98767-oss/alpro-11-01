package main
import "fmt"
func konversi(Km, m, cm int) int {
hasil := (Km * 100000) + (m*100) + cm
return  hasil
}

func main() {
	var Km, m, cm int
	fmt.Scan(&Km, &m, &cm)
	hasil := konversi(Km, m ,cm)
	fmt.Println("Hasil konversi =", hasil, "cm")
}