package main

import (
	"fmt"
	"sort"
)

func main() {
	fmt.Println("welcome to slice class ")

	var fruitlist = []string{"apple", "banana", "cherry"}
	fmt.Printf("Type of fruit list is %T \n", fruitlist)

	fruitlist = append(fruitlist, "mango", "orange")
	fmt.Println(fruitlist)

	fruitlist = append(fruitlist[1:3])
	fmt.Println(fruitlist)

	highScore := make([]int, 4)

	highScore[0] = 10
	highScore[1] = 50
	highScore[2] = 30
	highScore[3] = 40
	// highScore[4] = 80
	highScore = append(highScore, 80, 90, 100)
	fmt.Println("High scores:", highScore)

	sort.Ints(highScore)
	fmt.Println(highScore)

	//how to remove a value from slices based on index
	var courses = []string{"reactjs", "javascript", "swift", "python", "ruby"}
	fmt.Println(courses)

	var index int = 2

	courses = append(courses[:index], courses[index+1:]...)
	fmt.Println(courses)

}
