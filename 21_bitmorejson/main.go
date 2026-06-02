package main

import (
	"encoding/json"
	"fmt"
)

type course struct {
	Name     string `json:"coursename"`
	Price    int
	Email    string
	Platform string   `json:"website"`
	Password string   `json:"-"`
	Tags     []string `json:"tags,omitempty"`
}

func main() {
	EncodeJson()
}
func EncodeJson() {
	lcoCourses := []course{
		{"ReactJs Bootcamp", 299, "arnabpachal204@gmail.com", "udemy", "123", []string{"web-dev", "js"}},
		{"MernJs Bootcamp", 599, "arnabpachal204@gmail.com", "udemy", "123", []string{"web-dev", "Angularjs"}},
	}

	//package this data as Json data
	finaljson, err := json.MarshalIndent(lcoCourses, "", "\t")
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s\n", finaljson)
}
