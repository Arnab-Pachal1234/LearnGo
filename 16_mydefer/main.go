package main

import "fmt"

func main() {
	// x := 0
	// defer fmt.Printf("the value of x in defer is %v", x+2)
	// x += 3
	// fmt.Printf("The value of x is : %v", x)

	defer fmt.Println("world")
	defer fmt.Println("One")
	defer fmt.Println("Two")
	fmt.Println("Hello")
	myDefer()

}

func myDefer() {
	for i := 0; i < 5; i++ {
		defer fmt.Println(i)
	}
}
