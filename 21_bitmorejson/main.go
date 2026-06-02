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
	// EncodeJson()
	DecodeJson()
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

func DecodeJson() {
	jsonDataFromWeb := []byte(`
	{
	"coursename" : "ReactJs BootCamp",
	"price" : 299,
	"website" : "google.com",
	"tags":["web-dev","js"]
	}`)

	var lcoCourse course
	checkValid := json.Valid(jsonDataFromWeb)

	if checkValid {
		fmt.Println("JSON was valid")
		json.Unmarshal(jsonDataFromWeb, &lcoCourse)
		fmt.Printf("%#v\n", lcoCourse)
		fmt.Printf("%s", lcoCourse.Name)
	} else {
		fmt.Println("JSON was Invalid")
	}
	var myOnlineData map[string]interface{}
	json.Unmarshal(jsonDataFromWeb, &myOnlineData)
	fmt.Printf("%#v\n", lcoCourse)

	for k, v := range myOnlineData {
		fmt.Printf("Key is %v and value is %v and Type is %T \n", k, v, v)
	}
}
