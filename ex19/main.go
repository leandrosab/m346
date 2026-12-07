package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
)

func fizzBuzz(i int) string {
	switch {
	case i%15 == 0:
		return "FizzBuzz"
	case i%3 == 0:
		return "Fizz"
	case i%5 == 0:
		return "Buzz"
	default:
		return strconv.Itoa(i)
	}
}

func handleFizzBuzz(w http.ResponseWriter, r *http.Request) {
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil {
		http.Error(w, "n must be an integer", http.StatusBadRequest)
		return
	}
	if n < 0 {
		http.Error(w, "n must not be negative", http.StatusBadRequest)
		return
	}
	for i := 1; i <= n; i++ {
		fmt.Fprintln(w, fizzBuzz(i))
	}
}

func main() {
	http.HandleFunc("GET /fizzbuzz/{n}", handleFizzBuzz)

	log.Println("listening on localhost:1900")
	log.Fatal(http.ListenAndServe("localhost:1900", nil))
}
