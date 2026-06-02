package main

import "fmt"

func main() {
	fmt.Println("welcome to array class")

	var fruitlist [4]string

	fruitlist[0] = "apple"
	fruitlist[1] = "tomato"
	fruitlist[3] = "banana"

	fmt.Println("Fruit list is ", fruitlist)
	fmt.Println("len of Fruit list is ", len(fruitlist))

	var veglist = [3]string{"potato", "beans", "mushroom"}
	fmt.Println("vegy list is ", veglist)
}
