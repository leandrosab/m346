package main

import "fmt"

func main() {
	var users = []string{"alice", "bob", "charlene", "dan", "erica", "freddy"}
	var servers = []string{"web", "db", "proxy", "backup"}
	var needed = make([]string, len(users)*len(servers)) // 6 users * 4 servers = 24 hostnames
	i := 0
	for _, u := range users {
		for _, s := range servers {
			hostname := fmt.Sprintf("%s_%s", u, s)
			needed[i] = hostname
			i++
			fmt.Printf("added %-16s filled=%2d len=%2d cap=%2d\n", hostname, i, len(needed), cap(needed))
		}
	}
	fmt.Printf("needed %d servers: %v\n", len(needed), needed)
}

// Beobachtung ohne make (var needed []string + append):
// Die Länge wächst bei jedem Durchlauf um 1, die Kapazität aber sprunghaft
// (1, 2, 4, 8, 16, 32). Bei jedem Sprung wird ein neues, grösseres Array
// alloziert und der bisherige Inhalt umkopiert.
// Mit make und der vorberechneten Grösse (24) wird nur einmal alloziert;
// Länge und Kapazität bleiben konstant bei 24, die Elemente werden direkt
// per Index geschrieben statt mit append angehängt.
