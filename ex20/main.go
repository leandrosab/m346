package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
)

// fib computes the n-th Fibonacci number recursively (fib(0) = fib(1) = 1).
func fib(n uint) uint {
	if n < 2 {
		return 1
	}
	return fib(n-1) + fib(n-2)
}

var cache = map[uint]uint{0: 1, 1: 1}
var cacheMutex sync.Mutex // handlers run concurrently, so the map must be protected

// fibCached computes the n-th Fibonacci number and stores every
// computed value (including intermediate results) in the cache.
func fibCached(n uint) uint {
	if v, ok := cache[n]; ok {
		return v
	}
	v := fibCached(n-1) + fibCached(n-2)
	cache[n] = v
	return v
}

func parseN(w http.ResponseWriter, r *http.Request) (uint, bool) {
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil {
		http.Error(w, "n must be an integer", http.StatusBadRequest)
		return 0, false
	}
	if n < 0 {
		http.Error(w, "n must not be negative", http.StatusBadRequest)
		return 0, false
	}
	return uint(n), true
}

// GET /fibonacci/{n}: the first n Fibonacci numbers, computed without cache
func handleFibonacci(w http.ResponseWriter, r *http.Request) {
	n, ok := parseN(w, r)
	if !ok {
		return
	}
	for i := uint(0); i < n; i++ {
		fmt.Fprintln(w, fib(i))
	}
}

// GET /fibonacci/cached/{n}: the first n Fibonacci numbers, computed with cache
func handleFibonacciCached(w http.ResponseWriter, r *http.Request) {
	n, ok := parseN(w, r)
	if !ok {
		return
	}
	cacheMutex.Lock()
	defer cacheMutex.Unlock()
	for i := uint(0); i < n; i++ {
		fmt.Fprintln(w, fibCached(i))
	}
}

func main() {
	http.HandleFunc("GET /fibonacci/{n}", handleFibonacci)
	http.HandleFunc("GET /fibonacci/cached/{n}", handleFibonacciCached)

	log.Println("listening on localhost:2000")
	log.Fatal(http.ListenAndServe("localhost:2000", nil))
}

// Performance-Vergleich (gemessen):
// time curl 'http://localhost:2000/fibonacci/40'        -> ca. 1.27s
// time curl 'http://localhost:2000/fibonacci/cached/40' -> ca. 0.2s (bei weiteren Aufrufen noch schneller)
// Ohne Cache wird fib(n) exponentiell oft rekursiv aufgerufen, mit Cache
// wird jeder Wert nur ein einziges Mal berechnet.
