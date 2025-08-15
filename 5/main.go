package main

import "fmt"

func main() {
	var myList [3]int
	myList[0] = 10
	myList[1] = 20
	myList[2] = 30

	// fmt.Println(myList[len(myList)-1]) // last value

	for index, value := range myList {
		fmt.Printf("O valor do índice é %d e o valor é %d\n", index, value)
	}
}
