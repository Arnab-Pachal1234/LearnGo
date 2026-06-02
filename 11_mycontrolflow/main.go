package main

import "fmt"

func main() {
	fmt.Println("If Else in golang")
	loginCount := 23

	var result string
	if loginCount < 10 {
		result = "Regular user"
	} else if loginCount > 10 {
		result = "Watch Out"
	} else {
		result = "Exactly 10 login coount"
	}
	fmt.Println(result)

	if num := 3; num < 10 {
		fmt.Println("Num is less than 10")
	} else {
		fmt.Println("Num is Not less than 10")
	}
}
