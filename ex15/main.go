package main

import (
	"fmt"
	"math"
)

// computeHypotenuse computes the hypotenuse c from the two short sides a and b.
func computeHypotenuse(a, b float64) float64 {
	return math.Sqrt(math.Pow(a, 2) + math.Pow(b, 2))
}

type ShortSides struct {
	a float64
	b float64
}

// Hypotenuse computes the hypotenuse of the short sides s.
func (s ShortSides) Hypotenuse() float64 {
	return math.Sqrt(math.Pow(s.a, 2) + math.Pow(s.b, 2))
}

func main() {
	fmt.Println(computeHypotenuse(3, 4))  // 5
	fmt.Println(computeHypotenuse(5, 12)) // 13
	fmt.Println(computeHypotenuse(1, 1))  // 1.4142135623730951

	// Erweiterung: Methode auf ShortSides
	fmt.Println(ShortSides{3, 4}.Hypotenuse())  // 5
	fmt.Println(ShortSides{5, 12}.Hypotenuse()) // 13
	fmt.Println(ShortSides{1, 1}.Hypotenuse())  // 1.4142135623730951
}
