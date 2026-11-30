package main

import "fmt"

type geoCircle struct {
	area, circumference float64
}

type circle struct {
	radius   float64
	color    string
	property geoCircle
}

func isiData(lingkaran *circle) {
	fmt.Scan(&lingkaran.radius)
	fmt.Scan(&lingkaran.color)
}

func hitung(lingkaran *circle) {
	lingkaran.property.area = 3.14 * lingkaran.radius * lingkaran.radius
	lingkaran.property.circumference = 2 * 3.14 * lingkaran.radius
}

func main() {
	var lingkaran circle

	isiData(&lingkaran)
	hitung(&lingkaran)

	fmt.Println(lingkaran.property.area)
	fmt.Println(lingkaran.property.circumference)
}