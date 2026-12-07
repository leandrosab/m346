package main

import "fmt"

func convertCelsiusToFahrenheit(c float64) float64 {
	return c*9/5 + 32
}

func convertFahrenheitToCelsius(f float64) float64 {
	return (f - 32) * 5 / 9
}

type Celsius float64
type Fahrenheit float64

func (c Celsius) ConvertToFahrenheit() Fahrenheit {
	return Fahrenheit(c*9/5 + 32)
}

func (f Fahrenheit) ConvertToCelsius() Celsius {
	return Celsius((f - 32) * 5 / 9)
}

func main() {
	fmt.Println(convertCelsiusToFahrenheit(23.0))  // 73.4
	fmt.Println(convertCelsiusToFahrenheit(0.0))   // 32
	fmt.Println(convertCelsiusToFahrenheit(100.0)) // 212

	fmt.Println(convertFahrenheitToCelsius(73.4)) // 23.000000000000004 (Rundungsfehler bei float64)
	fmt.Println(convertFahrenheitToCelsius(32.0)) // 0
	fmt.Println(convertFahrenheitToCelsius(212))  // 100

	// Erweiterung: Methoden
	var cozy Celsius = 23.0
	fmt.Println(cozy.ConvertToFahrenheit()) // 73.4
	var freezing Celsius = 0.0
	fmt.Println(freezing.ConvertToFahrenheit()) // 32
	var boiling Celsius = 100.0
	fmt.Println(boiling.ConvertToFahrenheit()) // 212

	var warm Fahrenheit = 73.4
	fmt.Println(warm.ConvertToCelsius()) // 23.000000000000004
	var cold Fahrenheit = 15.3
	fmt.Println(cold.ConvertToCelsius()) // -9.277777777777779

	// Zusatzfrage: Welche Notation ist übersichtlicher?
	fmt.Println(convertFahrenheitToCelsius(convertCelsiusToFahrenheit(23.0))) // 23.000000000000004
	var c Celsius = 23
	fmt.Println(c.ConvertToFahrenheit().ConvertToCelsius()) // 23.000000000000004
	// Antwort: Die Methoden-Notation ist übersichtlicher, weil sie von links
	// nach rechts in der Reihenfolge der Umrechnung gelesen werden kann.
	// Zudem verhindern die Typen Celsius/Fahrenheit, dass man versehentlich
	// einen Fahrenheit-Wert als Celsius-Wert behandelt.
}
