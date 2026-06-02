package main

import "fmt"

func main() {
	fmt.Println("Struct is golang")
	//no inheritantce in golang ; No super or parent
	arnab := User{"Arnab", "arnabpachal2004@gmail.com", true, 16}
	fmt.Printf("hitesh details are : %+v \n", arnab)
	fmt.Printf("hitesh details email is %v \n", arnab.Email)
	arnab.GetStatus()
}

type User struct {
	Name   string
	Email  string
	status bool
	Age    int
}

func (u User) GetStatus() {
	fmt.Println("Is user active : ", u.status)
}

func (u User) NewMail() {
	u.Email = "test@go.dev"
	fmt.Println("The Email  of the user is ", u.Email)
}
