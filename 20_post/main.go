package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
)

func main() {
	fmt.Println("This is the Post Class of localhost:8000")
	PerformPostJsonRequest()
}

func PerformPostJsonRequest() {
	const myurl = "http://localhost:8000/post"
	//fake json

	requestbody := strings.NewReader(`
	{
	"coursename" : "Lets go with golang",
	"price": 100
	}`)

	response, err := http.Post(myurl, "application/json", requestbody)
	if err != nil {
		panic(err)
	}
	defer response.Body.Close()
	content, _ := ioutil.ReadAll(response.Body)
	fmt.Println(string(content))
}
