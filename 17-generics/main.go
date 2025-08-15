package main

import "fmt"

func main() {
	m := map[string]int{"John": 1000, "Josh": 2000}
	m2 := make(map[string]float64)
	m2["John"] = 100.20
	m2["Josh"] = 200.20

	fmt.Println(sum(m))
	fmt.Println(sum(m2))
}

// Number Constraint
type Number interface {
	~int | ~float64
}

func sum[T Number](m map[string]T) T {
	var total T
	for _, v := range m {
		total += v
	}
	return total
}
