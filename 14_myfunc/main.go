package main

import "fmt"

func main() {
	fmt.Println("welcome to functions in golang")
	greeter()

	result := adder(3, 5)
	fmt.Println("the result is : ", result)

	pro_result := proAdder(2, 4, 5, 7, 9, 12)
	fmt.Println("The Proresult is : ", pro_result)

}

func greeter() {
	fmt.Println("Hello from Golang")
}
func adder(valone int, valTwo int) int {
	return valTwo + valone
}

//variadict function with 3 dots
func proAdder(values ...int) int {
	total := 0
	for _, val := range values {
		total += val
	}
	return total
}
