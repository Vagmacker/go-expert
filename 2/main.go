package main

const a = "Global scope"

var (
	b bool    // infer type as boolean
	c int     // infer type as integer
	d float64 // infer type as float | decimal | double
)

// can be declared with initial value
var (
	e bool    = true
	f int     = 1
	g float64 = 1.2
)

func main() {
	println(a)
	println(b)
	println(c)
	println(d)

	println(e)
	println(f)
	println(g)

	h := "Declaration and attribution"

	println(h)
}
