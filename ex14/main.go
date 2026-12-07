package main

import (
	"errors"
	"fmt"
)

// computeGrade computes a grade in the range [1.0;6.0] from the points achieved.
func computeGrade(gotPoints, maxPoints float64) (float64, error) {
	if maxPoints <= 0 {
		return 0, errors.New("maxPoints must be greater than 0")
	}
	if gotPoints < 0 {
		return 0, errors.New("gotPoints must not be negative")
	}
	if gotPoints > maxPoints {
		return 0, fmt.Errorf("gotPoints (%.1f) must not exceed maxPoints (%.1f)", gotPoints, maxPoints)
	}
	return gotPoints/maxPoints*5 + 1, nil
}

func printGrade(gotPoints, maxPoints float64) {
	grade, err := computeGrade(gotPoints, maxPoints)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(grade)
}

func main() {
	printGrade(17.5, 28.0) // 4.125
	printGrade(30.0, 30.0) // 6
	printGrade(12.0, 40.0) // 2.5

	// Zusatzaufgabe: sinnlose Argumente
	printGrade(-3.0, 20.0) // error: gotPoints must not be negative
	printGrade(25.0, 20.0) // error: gotPoints (25.0) must not exceed maxPoints (20.0)
	printGrade(10.0, 0.0)  // error: maxPoints must be greater than 0
}
