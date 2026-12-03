package main

import "fmt"

func main() {
	var c float64
	fmt.Print("Enter temperature in Celsius: ")
	fmt.Scan(&c)
	fmt.Printf("%.1f C = %.1f F\n", c, c*9/5+32)
}
