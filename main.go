package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
)

// CelsiusToFahrenheit converts degrees Celsius to degrees Fahrenheit.
func CelsiusToFahrenheit(c float64) float64 {
	return c*9/5 + 32
}

// FahrenheitToCelsius converts degrees Fahrenheit to degrees Celsius.
func FahrenheitToCelsius(f float64) float64 {
	return (f - 32) * 5 / 9
}

func main() {
	reverse := flag.Bool("f", false, "treat the input as Fahrenheit and convert to Celsius")
	flag.Parse()

	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: temperature-converter-go [-f] <temperature>")
		os.Exit(2)
	}
	value, err := strconv.ParseFloat(flag.Arg(0), 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid temperature %q\n", flag.Arg(0))
		os.Exit(2)
	}
	if *reverse {
		fmt.Printf("%.1f F = %.1f C\n", value, FahrenheitToCelsius(value))
	} else {
		fmt.Printf("%.1f C = %.1f F\n", value, CelsiusToFahrenheit(value))
	}
}
