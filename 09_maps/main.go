package main

import (
	"fmt"
)

func main() {

	fmt.Println("Maps in golang")
	language := make(map[string]string)

	language["Js"] = "Javascript"
	language["Py"] = "Python"
	language["Rb"] = "Ruby"

	fmt.Println("List of all languages ", language)
	fmt.Println("Js ", language["Js"])

	delete(language, "Rb")

	for key, value := range language {
		fmt.Printf("For key %v , value is %v \n", key, value)
	}
}
