package main

import "fmt"

func main() {
	salaries := map[string]int{"John": 1000} // or make(map[string]int)

	// print John's salary
	fmt.Println(salaries["John"])

	// add new salary
	salaries["Josh"] = 1200

	for name, salary := range salaries {
		fmt.Printf("The salary of %s is %d\n", name, salary)
	}
}
