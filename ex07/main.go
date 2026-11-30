package main

import "fmt"

func main() {
	// TODO: create a map called "modules"
	modules := make(map[int]string)
	modules[104] = "Go Programming"
	modules[117] = "Web Development"
	modules[346] = "Data Science"

	fmt.Println("Modul 104:", modules[104])
	fmt.Println("Modul 117:", modules[117])
	fmt.Println("Modul 346:", modules[346])

	// TODO: delete one
	delete(modules, 117)
	// TODO: add one
	modules[205] = "Machine Learning"
	// TODO: replace one
	modules[104] = "Advanced Go Programming"
	fmt.Println(modules)
}