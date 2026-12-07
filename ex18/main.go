package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// toCelsius converts a temperature of the given unit into degrees Celsius.
func toCelsius(unit string, temp float64) (float64, bool) {
	switch unit {
	case "C":
		return temp, true
	case "F":
		return (temp - 32.0) * 5.0 / 9.0, true
	case "K":
		return temp - 273.15, true
	default:
		return 0, false
	}
}

// fromCelsius converts a temperature in degrees Celsius into the given unit.
func fromCelsius(unit string, celsius float64) (float64, bool) {
	switch unit {
	case "C":
		return celsius, true
	case "F":
		return celsius*9.0/5.0 + 32.0, true
	case "K":
		return celsius + 273.15, true
	default:
		return 0, false
	}
}

func handleTempConv(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	from := strings.ToUpper(query.Get("from"))
	to := strings.ToUpper(query.Get("to"))

	temp, err := strconv.ParseFloat(query.Get("temp"), 64)
	if err != nil {
		http.Error(w, fmt.Sprintf("temp '%s' is not numeric", query.Get("temp")), http.StatusBadRequest)
		return
	}

	celsius, ok := toCelsius(from, temp)
	if !ok {
		http.Error(w, fmt.Sprintf("unsupported unit from='%s' (use C, F or K)", from), http.StatusBadRequest)
		return
	}

	result, ok := fromCelsius(to, celsius)
	if !ok {
		http.Error(w, fmt.Sprintf("unsupported unit to='%s' (use C, F or K)", to), http.StatusBadRequest)
		return
	}

	fmt.Fprintf(w, "%.2f\n", result)
}

func main() {
	http.HandleFunc("GET /tempconv", handleTempConv)

	log.Println("listening on localhost:1800")
	log.Fatal(http.ListenAndServe("localhost:1800", nil))
}
