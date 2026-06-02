package main

import "fmt"

func main() {
	fmt.Println("welcome to the class of pointer")
	// var ptr *int
	// fmt.Println("the value of pointer is ", ptr)

	mynumber := 23
	var ptr = &mynumber
	fmt.Println("pointer value:", ptr)

	*ptr = *ptr * 2
	fmt.Println("The newvalue is :", mynumber)

}
