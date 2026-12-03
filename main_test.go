package main

import (
	"math"
	"testing"
)

func TestCelsiusToFahrenheit(t *testing.T) {
	cases := map[float64]float64{0: 32, 100: 212, -40: -40, 37: 98.6}
	for c, want := range cases {
		if got := CelsiusToFahrenheit(c); math.Abs(got-want) > 0.01 {
			t.Errorf("CelsiusToFahrenheit(%v) = %v, want %v", c, got, want)
		}
	}
}

func TestFahrenheitToCelsius(t *testing.T) {
	cases := map[float64]float64{32: 0, 212: 100, -40: -40}
	for f, want := range cases {
		if got := FahrenheitToCelsius(f); math.Abs(got-want) > 0.01 {
			t.Errorf("FahrenheitToCelsius(%v) = %v, want %v", f, got, want)
		}
	}
}
