package main

import (
	"fmt"
	"math"
)

// computeDiscriminant computes D = b^2 - 4ac.
func computeDiscriminant(a, b, c float64) float64 {
	return math.Pow(b, 2) - 4*a*c
}

// computeQuadraticFormula solves ax^2 + bx + c = 0 and returns all real solutions.
func computeQuadraticFormula(a, b, c float64) []float64 {
	d := computeDiscriminant(a, b, c)
	switch {
	case d > 0:
		x1 := (-b + math.Sqrt(d)) / (2 * a)
		x2 := (-b - math.Sqrt(d)) / (2 * a)
		return []float64{x1, x2}
	case d == 0:
		return []float64{-b / (2 * a)}
	default:
		return []float64{}
	}
}

func main() {
	fmt.Println(computeQuadraticFormula(3, 4, 1)) // [-0.3333333333333333 -1]
	fmt.Println(computeQuadraticFormula(2, 4, 2)) // [-1]
	fmt.Println(computeQuadraticFormula(3, 4, 2)) // []

	// Erweiterung: Diskriminante separat getestet
	fmt.Println(computeDiscriminant(3, 4, 1)) // 4
	fmt.Println(computeDiscriminant(2, 4, 2)) // 0
	fmt.Println(computeDiscriminant(3, 4, 2)) // -8
}
