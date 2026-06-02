package main

import (
	"fmt"
	"net/url"
)

const myurl string = "https://www.google.com/search?q=apple&sxsrf=ANbL-n5dLh6ifeI5QwIyFHhFGI4fwqnyPQ%3A1780333780066"

func main() {
	fmt.Println("welcome to handling URLs in golang")
	result, _ := url.Parse(myurl)
	fmt.Println(result.Scheme)
	fmt.Println(result.Host)
	fmt.Println(result.Path)
	fmt.Println(result.Port())
	fmt.Println(result.RawQuery)
	qparams := result.Query()
	fmt.Printf("The type of query params are %T \n", qparams)

	for key, val := range qparams {
		fmt.Printf("Param Key is %v and value is %v", key, val)
	}
	partsOfUrl := &url.URL{
		Scheme: "https",
		Host:   "arnabpachal.vercel.app",
		Path:   "/",
	}
	anotherurl := partsOfUrl.String()
	fmt.Println(anotherurl)
}
