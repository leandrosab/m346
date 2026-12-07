package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
)

type Address struct {
	Street string `json:"street"`
	Number string `json:"number"`
	Zip    string `json:"zip"`
	City   string `json:"city"`
}

var (
	addresses []Address
	mutex     sync.Mutex
)

// parseIndex reads {index} from the path and checks that it exists.
// The caller must hold the mutex.
func parseIndex(w http.ResponseWriter, r *http.Request) (int, bool) {
	index, err := strconv.Atoi(r.PathValue("index"))
	if err != nil || index < 0 || index >= len(addresses) {
		http.Error(w, fmt.Sprintf("no address at index %s", r.PathValue("index")), http.StatusNotFound)
		return 0, false
	}
	return index, true
}

func decodeAddress(w http.ResponseWriter, r *http.Request) (Address, bool) {
	var address Address
	if err := json.NewDecoder(r.Body).Decode(&address); err != nil {
		http.Error(w, "invalid address payload: "+err.Error(), http.StatusBadRequest)
		return address, false
	}
	return address, true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

// POST /address: add an address and return the index used
func addAddress(w http.ResponseWriter, r *http.Request) {
	address, ok := decodeAddress(w, r)
	if !ok {
		return
	}
	mutex.Lock()
	defer mutex.Unlock()
	addresses = append(addresses, address)
	writeJSON(w, http.StatusCreated, map[string]int{"index": len(addresses) - 1})
}

// GET /address: return all addresses as JSON array
func listAddresses(w http.ResponseWriter, r *http.Request) {
	mutex.Lock()
	defer mutex.Unlock()
	result := addresses
	if result == nil {
		result = []Address{} // encode as [] instead of null
	}
	writeJSON(w, http.StatusOK, result)
}

// GET /address/{index}: return a single address
func getAddress(w http.ResponseWriter, r *http.Request) {
	mutex.Lock()
	defer mutex.Unlock()
	index, ok := parseIndex(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, addresses[index])
}

// PUT /address/{index}: replace the address at index
func replaceAddress(w http.ResponseWriter, r *http.Request) {
	mutex.Lock()
	defer mutex.Unlock()
	index, ok := parseIndex(w, r)
	if !ok {
		return
	}
	address, ok := decodeAddress(w, r)
	if !ok {
		return
	}
	addresses[index] = address
	w.WriteHeader(http.StatusNoContent)
}

// DELETE /address/{index}: remove the address at index
func deleteAddress(w http.ResponseWriter, r *http.Request) {
	mutex.Lock()
	defer mutex.Unlock()
	index, ok := parseIndex(w, r)
	if !ok {
		return
	}
	addresses = append(addresses[:index], addresses[index+1:]...)
	w.WriteHeader(http.StatusNoContent)
}

func main() {
	http.HandleFunc("POST /address", addAddress)
	http.HandleFunc("GET /address", listAddresses)
	http.HandleFunc("GET /address/{index}", getAddress)
	http.HandleFunc("PUT /address/{index}", replaceAddress)
	http.HandleFunc("DELETE /address/{index}", deleteAddress)

	log.Println("listening on localhost:2100")
	log.Fatal(http.ListenAndServe("localhost:2100", nil))
}
