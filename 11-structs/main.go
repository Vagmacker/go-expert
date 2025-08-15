package main

import (
	"fmt"
)

type Address struct {
	StreetName string
}

type Person struct {
	Name    string
	Age     int
	Active  bool
	Address Address
}

func (p *Person) Deactivate() {
	p.Active = false
}

func main() {
	person := Person{
		Name:   "John",
		Age:    25,
		Active: true,
		Address: Address{
			StreetName: "",
		},
	}

	fmt.Printf("Name: %s\n Age: %d\n Active: %t\n\n", person.Name, person.Age, person.Active)

	person.Deactivate()

	fmt.Printf("Name: %s\n Age: %d\n Active: %t", person.Name, person.Age, person.Active)
}
