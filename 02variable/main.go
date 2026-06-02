package main

import "fmt"
const LoginToken string = "arnab" //public
func main(){
	var username string = "arnab"
	fmt.Println(username)
	fmt.Printf("Variable is of type %T \n",username)
	
	var isLoggedIn bool = true
	fmt.Println(isLoggedIn)

	var smallVal uint8 = 255
	fmt.Println(smallVal)
	fmt.Printf("Variable is of type %T \n",smallVal)

	var floatval float64 = 255.455555555548888888889
	fmt.Println(floatval)
	fmt.Printf("Variable is of type %T \n",floatval)

	/* default values and some aliases*/
	var defaultvar int
	fmt.Println(defaultvar)

	//implicit type
	var website int = 12
	fmt.Println("Vaiable is of type is %T \n",website)

	//inside any  method you can only use walrus operator
	numberofOperators := 3000
	fmt.Println(numberofOperators)

	fmt.Println(LoginToken)
}
