package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

const url = "https://official-joke-api.appspot.com/random_joke"

func main() {
	fmt.Println("This is web request learning")
	response, err := http.Get(url)
	if err != nil {
		panic(err)
	}
	body := response.Body
	fmt.Printf("the body is %v ", body)
	fmt.Printf("Response is of Type : %T \n", response)

	defer response.Body.Close() //it is our responsibility to close the connection
	databytes, err := ioutil.ReadAll(response.Body)
	if err != nil {
		panic(err)
	}
	content := string(databytes)
	fmt.Println("The content is :  ", content)
}
