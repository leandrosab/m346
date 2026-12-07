
package main

import "fmt"

type Student struct {
    FirstName string
    LastName  string
}

type Class struct {
    Students []Student
}

func main() {

    class1 := Class{
        Students: []Student{
            {FirstName: "Max", LastName: "Muster"},
            {FirstName: "Anna", LastName: "Meier"},
            {FirstName: "Tim", LastName: "Müller"},
        },
    }

    class2 := Class{
        Students: []Student{
            {FirstName: "Lisa", LastName: "Schmidt"},
            {FirstName: "Tom", LastName: "Weber"},
            {FirstName: "Laura", LastName: "Fischer"},
        },
    }

    modules := map[int][]Class{
        346: {class1, class2},
        347: {class1},
        348: {class2},
    }

    for moduleNumber, classes := range modules {
        fmt.Println("Modul:", moduleNumber)

        for i, class := range classes {
            fmt.Println(" Klasse:", i+1)

            for _, student := range class.Students {
                fmt.Println("  Schüler:", student.FirstName, student.LastName)
            }
        }
    }
}
