package main
import "fmt"
func kuadran(x, y int) string {
	if x == 0 && y == 0 {
		return "Titik asal"
	} else if x == 0 {
		return  "sumbu y"
	} else if y == 0 {
		return "sumbu x"
	} else if x > 0 && y > 0 {
		return "kuadran I"
	}else if x < 0 && y > 0 {
		return "Kuadran II"
	} else if x < 0 && y < 0 {
		return "Kuadran III"
	} else {
		return "Kuadran IV"
	}
}

func main() {
	var x, y int

	fmt.Scan(&x, &y)

	hasil := kuadran(x, y)

	fmt.Println(hasil)
}
