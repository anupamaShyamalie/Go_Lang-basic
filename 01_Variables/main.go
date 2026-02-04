package main

import "fmt" 

// jwtTkn := 4000 - no var sntax dosnt allow to make outside the function

const LoginCre = 4000 // "L" a public key word -  

func main() {

	var username string = "Anu"
	fmt.Println(username)
	fmt.Printf("variable type is %T \n" , username)

	var isLogged bool = true
	fmt.Printf("TYPE IS : %T \n" ,isLogged)

	var smallVal uint8 = 255
	fmt.Printf("TYPE IS %T \n" , smallVal)

	var smallValFlt float32 = 255.5555555555555555555667
	fmt.Println(smallValFlt)

	//Default value
	var anothervariable int
	fmt.Println(anothervariable)
	fmt.Printf("type is %T \n" ,anothervariable)

	var checkString string
	fmt.Println(checkString)
	fmt.Printf("type = %T",checkString)

	//Implicit way
	var website = "g.com"
	fmt.Println(website)

	//no var style
	numberOfUser := 4000
	fmt.Println(numberOfUser)
}
