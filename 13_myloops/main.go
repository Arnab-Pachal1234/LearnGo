package main

import "fmt"

func main() {
	fmt.Println("welcome to loops in golang")
	days := []string{"sunday", "monday", "tuesday", "wednesday", "friday", "saturday"}

	// for d := 0; d < len(days); d++ {
	// 	fmt.Println(days[d])
	// }

	// for i := range days {
	// 	fmt.Println(days[i])
	// }

	for index, day := range days {
		fmt.Printf("index is : %v and value is %v \n", index, day)
	}

	value := 1
	for value < 10 {
		if value == 2 {
			value++
			goto arnab
		}
		if value == 5 {
			break
		}
		fmt.Println("valus is :", value)
		value++
	}

arnab:
	fmt.Println("Hey, I am Arnab")

}
